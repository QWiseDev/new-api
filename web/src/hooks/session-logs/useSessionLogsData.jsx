import { useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { API, showError, showSuccess } from '../../helpers';

const DEFAULT_PAGE_SIZE = 20;

export const useSessionLogsData = () => {
  const { t } = useTranslation();
  const params = useMemo(() => new URLSearchParams(window.location.search), []);
  const [logs, setLogs] = useState([]);
  const [logCount, setLogCount] = useState(0);
  const [activePage, setActivePage] = useState(1);
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);
  const [loading, setLoading] = useState(false);
  const [filters, setFilters] = useState({
    user_id: params.get('user_id') || '',
    username: '',
    request_id: '',
    model_name: '',
    path: '',
  });
  const [detailVisible, setDetailVisible] = useState(false);
  const [detailLoading, setDetailLoading] = useState(false);
  const [selectedLog, setSelectedLog] = useState(null);

  const queryString = (page, size) => {
    const query = new URLSearchParams();
    query.set('p', page);
    query.set('page_size', size);
    Object.entries(filters).forEach(([key, value]) => {
      if (value !== '') {
        query.set(key, value);
      }
    });
    return query.toString();
  };

  const loadLogs = async (page = activePage, size = pageSize) => {
    setLoading(true);
    try {
      const res = await API.get(`/api/session-log/requests?${queryString(page, size)}`);
      const { success, message, data } = res.data;
      if (success) {
        setLogs((data.items || []).map((item) => ({ ...item, key: item.id })));
        setLogCount(data.total || 0);
        setActivePage(data.page || page);
      } else {
        showError(message);
      }
    } finally {
      setLoading(false);
    }
  };

  const openDetail = async (record) => {
    setDetailVisible(true);
    setDetailLoading(true);
    try {
      const res = await API.get(`/api/session-log/requests/${record.id}`);
      const { success, message, data } = res.data;
      if (success) {
        setSelectedLog(data);
      } else {
        showError(message);
      }
    } finally {
      setDetailLoading(false);
    }
  };

  const clearOldLogs = async () => {
    const res = await API.delete('/api/session-log/requests');
    const { success, message, data } = res.data;
    if (success) {
      showSuccess(t('已清理 {{count}} 条日志', { count: data || 0 }));
      await loadLogs(1, pageSize);
    } else {
      showError(message);
    }
  };

  const handleFilterChange = (key, value) => {
    setFilters((prev) => ({ ...prev, [key]: value }));
  };

  const handleSearch = async () => {
    await loadLogs(1, pageSize);
  };

  const handlePageChange = (page) => {
    loadLogs(page, pageSize).then();
  };

  const handlePageSizeChange = (size) => {
    setPageSize(size);
    loadLogs(1, size).then();
  };

  useEffect(() => {
    loadLogs(1, DEFAULT_PAGE_SIZE).then();
  }, []);

  return {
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
  };
};
