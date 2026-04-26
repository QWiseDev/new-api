import React, { useMemo } from 'react';
import {
  Button,
  Drawer,
  Input,
  Popconfirm,
  Space,
  Table,
  Tag,
  Typography,
} from '@douyinfe/semi-ui';
import { isRoot } from '../../../helpers';

const { Text, Title } = Typography;

const formatTime = (timestamp) => {
  if (!timestamp) {
    return '';
  }
  return new Date(timestamp * 1000).toLocaleString();
};

const formatJsonBody = (body) => {
  if (!body) {
    return '';
  }
  try {
    return JSON.stringify(JSON.parse(body), null, 2);
  } catch {
    return body;
  }
};

const SessionLogsTable = ({
  t,
  logs,
  logCount,
  activePage,
  pageSize,
  loading,
  filters,
  handleFilterChange,
  handleSearch,
  handlePageChange,
  handlePageSizeChange,
  openDetail,
  clearOldLogs,
  detailVisible,
  setDetailVisible,
  detailLoading,
  selectedLog,
}) => {
  const columns = useMemo(
    () => [
      {
        title: 'ID',
        dataIndex: 'id',
        width: 80,
      },
      {
        title: t('时间'),
        dataIndex: 'captured_at',
        render: (value) => formatTime(value),
      },
      {
        title: t('用户'),
        dataIndex: 'username',
        render: (value, record) => value || record.user_id,
      },
      {
        title: t('模型'),
        dataIndex: 'model_name',
      },
      {
        title: t('路径'),
        dataIndex: 'path',
        ellipsis: true,
      },
      {
        title: 'Request ID',
        dataIndex: 'request_id',
        ellipsis: true,
      },
      {
        title: t('大小'),
        dataIndex: 'request_body_size',
        render: (value, record) => (
          <Space>
            <Text>{value}</Text>
            {record.truncated && <Tag color='orange'>{t('已截断')}</Tag>}
          </Space>
        ),
      },
      {
        title: '',
        dataIndex: 'operate',
        fixed: 'right',
        render: (_, record) => (
          <Button size='small' onClick={() => openDetail(record)}>
            {t('详情')}
          </Button>
        ),
      },
    ],
    [openDetail, t],
  );

  const formattedBody = formatJsonBody(selectedLog?.request_body || '');

  return (
    <div className='mt-[60px] px-2'>
      <div className='mb-3 flex flex-col gap-3 md:flex-row md:items-end md:justify-between'>
        <div>
          <Title heading={4}>{t('入参采集日志')}</Title>
          <Text type='tertiary'>{t('仅展示管理员已开启采集用户的后续请求入参')}</Text>
        </div>
        {isRoot() && (
          <Popconfirm
            title={t('确定要清理全部入参采集日志吗？')}
            content={t('此操作不会关闭用户采集开关')}
            onConfirm={clearOldLogs}
          >
            <Button type='danger'>{t('清理全部')}</Button>
          </Popconfirm>
        )}
      </div>
      <div className='mb-3 grid grid-cols-1 gap-2 md:grid-cols-6'>
        <Input
          placeholder={t('用户 ID')}
          value={filters.user_id}
          onChange={(value) => handleFilterChange('user_id', value)}
        />
        <Input
          placeholder={t('用户名')}
          value={filters.username}
          onChange={(value) => handleFilterChange('username', value)}
        />
        <Input
          placeholder='Request ID'
          value={filters.request_id}
          onChange={(value) => handleFilterChange('request_id', value)}
        />
        <Input
          placeholder={t('模型')}
          value={filters.model_name}
          onChange={(value) => handleFilterChange('model_name', value)}
        />
        <Input
          placeholder={t('路径')}
          value={filters.path}
          onChange={(value) => handleFilterChange('path', value)}
        />
        <Button type='primary' onClick={handleSearch}>
          {t('查询')}
        </Button>
      </div>
      <Table
        columns={columns}
        dataSource={logs}
        rowKey='id'
        loading={loading}
        size='small'
        scroll={{ x: 'max-content' }}
        pagination={{
          currentPage: activePage,
          pageSize,
          total: logCount,
          pageSizeOptions: [10, 20, 50, 100],
          showSizeChanger: true,
          onPageSizeChange: handlePageSizeChange,
          onPageChange: handlePageChange,
        }}
      />
      <Drawer
        title={t('入参详情')}
        visible={detailVisible}
        onCancel={() => setDetailVisible(false)}
        width={720}
      >
        {detailLoading ? (
          <Text>{t('加载中')}</Text>
        ) : (
          <Space vertical align='start' className='w-full'>
            <Text copyable={{ content: selectedLog?.request_id || '' }}>
              Request ID: {selectedLog?.request_id || ''}
            </Text>
            <Text>
              SHA256: {selectedLog?.request_body_sha256 || ''}
            </Text>
            <pre className='max-h-[70vh] w-full overflow-auto rounded border border-solid border-[var(--semi-color-border)] bg-[var(--semi-color-fill-0)] p-3 text-xs'>
              {formattedBody}
            </pre>
          </Space>
        )}
      </Drawer>
    </div>
  );
};

export default SessionLogsTable;
