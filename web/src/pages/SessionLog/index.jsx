import React from 'react';
import SessionLogsTable from '../../components/table/session-logs';
import { useSessionLogsData } from '../../hooks/session-logs/useSessionLogsData';

const SessionLog = () => {
  const data = useSessionLogsData();
  return <SessionLogsTable {...data} />;
};

export default SessionLog;
