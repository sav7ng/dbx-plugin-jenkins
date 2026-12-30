import React, { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Button,
  Flex,
  Popconfirm,
  Progress,
  Space,
  Switch,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { CloseCircleOutlined, CodeOutlined, ReloadOutlined, StopOutlined } from '@ant-design/icons';
import { invokeRPC } from '../bridge/dbx';
import { CopyableId } from '../components/CopyableId';
import { PageHeader } from '../components/PageHeader';
import { TableActionButton, TableActionGroup } from '../components/TableActionButton';
import { useWorkbench } from '../context/WorkbenchContext';
import { SPACE } from '../theme/theme';
import type { DashboardOverview, QueueItem, RunningBuildRef } from '../types/jenkins';
import { formatTimeAgo } from '../utils/format';

export const BuildsQueuePage: React.FC = () => {
  const { connectionId, locale, refreshTick, openBuildConsole } = useWorkbench();
  const isEn = locale === 'en';
  const [loading, setLoading] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [queueItems, setQueueItems] = useState<QueueItem[]>([]);
  const [runningBuilds, setRunningBuilds] = useState<RunningBuildRef[]>([]);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    if (!connectionId) return;
    setLoading(true);
    setError('');
    try {
      const [qRes, ov] = await Promise.all([
        invokeRPC<{ items: QueueItem[] }>('jenkins/queue/list', { connectionId }),
        invokeRPC<DashboardOverview>('jenkins/dashboard/overview', { connectionId }),
      ]);
      setQueueItems(qRes.items || []);
      setRunningBuilds(ov.runningBuilds || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [connectionId]);

  useEffect(() => {
    if (connectionId) void load();
  }, [connectionId, refreshTick, load]);

  useEffect(() => {
    if (!autoRefresh || !connectionId) return;
    const timer = window.setInterval(() => void load(), 5000);
    return () => window.clearInterval(timer);
  }, [autoRefresh, connectionId, load]);

  const handleCancelQueue = async (id: number) => {
    try {
      await invokeRPC('jenkins/queue/cancel', { connectionId, id });
      message.success(isEn ? 'Queue item cancelled' : '已取消排队项');
      void load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleStopBuild = async (rb: RunningBuildRef) => {
    if (!rb.buildFullName || !rb.buildNumber) return;
    try {
      await invokeRPC('jenkins/builds/stop', {
        connectionId,
        fullName: rb.buildFullName,
        number: rb.buildNumber,
        mode: 'stop',
      });
      message.success(isEn ? 'Stop signal sent' : '已发送停止指令');
      void load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const queueColumns: ColumnsType<QueueItem> = [
    {
      title: 'Queue ID',
      dataIndex: 'id',
      width: 110,
      render: (id) => <CopyableId id={id} prefix="#" />,
    },
    {
      title: isEn ? 'Job' : '任务',
      dataIndex: 'taskFullName',
      width: 240,
      ellipsis: true,
      render: (v) => <span className="mono-text">{v}</span>,
    },
    {
      title: isEn ? 'Flags' : '状态标记',
      width: 160,
      render: (_, r) => (
        <Space size={4} wrap>
          {r.blocked && <Tag color="warning">{isEn ? 'Blocked' : '阻塞'}</Tag>}
          {r.stuck && <Tag color="error">{isEn ? 'Stuck' : '卡死'}</Tag>}
          {r.buildable && !r.blocked && <Tag color="processing">{isEn ? 'Waiting' : '等待中'}</Tag>}
        </Space>
      ),
    },
    {
      title: isEn ? 'Wait Reason' : '等待原因',
      dataIndex: 'why',
      ellipsis: true,
      render: (v) => v || '-',
    },
    {
      title: isEn ? 'Queued' : '入队时间',
      dataIndex: 'inQueueSince',
      width: 120,
      render: (v) => <span className="tabular-nums">{formatTimeAgo(v, isEn)}</span>,
    },
    {
      title: isEn ? 'Actions' : '操作',
      width: 110,
      fixed: 'right',
      render: (_, r) => (
        <TableActionGroup>
          <Popconfirm
            title={isEn ? 'Cancel this queued build?' : '确认取消该排队构建？'}
            onConfirm={() => void handleCancelQueue(r.id)}
          >
            <TableActionButton
              icon={<CloseCircleOutlined />}
              label={isEn ? 'Cancel' : '取消'}
              tone="danger"
            />
          </Popconfirm>
        </TableActionGroup>
      ),
    },
  ];

  const runningColumns: ColumnsType<RunningBuildRef> = [
    {
      title: isEn ? 'Build' : '构建任务',
      width: 280,
      ellipsis: true,
      render: (_, r) => (
        <Typography.Link
          className="mono-text"
          onClick={() => r.buildFullName && r.buildNumber && openBuildConsole(r.buildFullName, r.buildNumber)}
        >
          {r.buildDisplay || `${r.buildFullName} #${r.buildNumber}`}
        </Typography.Link>
      ),
    },
    {
      title: isEn ? 'Node / Slot' : '节点 / 执行器',
      width: 180,
      render: (_, r) => <span className="mono-text">{`${r.nodeName} · #${r.executorNum}`}</span>,
    },
    {
      title: isEn ? 'Progress' : '进度',
      dataIndex: 'progress',
      width: 160,
      render: (p) => (
        p >= 0
          ? <Progress percent={p} size="small" status="active" />
          : <Tag color="processing">{isEn ? 'Running' : '运行中'}</Tag>
      ),
    },
    {
      title: isEn ? 'Actions' : '操作',
      width: 160,
      fixed: 'right',
      render: (_, r) => (
        <TableActionGroup>
          <TableActionButton
            icon={<CodeOutlined />}
            label={isEn ? 'Log' : '日志'}
            tone="primary"
            disabled={!r.buildFullName || !r.buildNumber}
            onClick={() => openBuildConsole(r.buildFullName, r.buildNumber)}
          />
          <Popconfirm
            title={isEn ? 'Stop this build?' : '确认停止该运行中构建？'}
            onConfirm={() => void handleStopBuild(r)}
          >
            <TableActionButton
              icon={<StopOutlined />}
              tooltip={isEn ? 'Stop' : '停止'}
              tone="danger"
              disabled={!r.buildFullName || !r.buildNumber}
            />
          </Popconfirm>
        </TableActionGroup>
      ),
    },
  ];

  return (
    <Flex vertical gap={SPACE.sm}>
      <PageHeader
        title={isEn ? 'Queue & Active Builds' : '队列与运行中构建'}
        subtitle={isEn ? 'Monitor waiting queue items and live builds across all executors.' : '实时监控构建排队原因与执行器上的运行中构建，支持一键追尾日志或中止。'}
        extra={
          <Space>
            <Space size={4}>
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                {isEn ? 'Auto 5s' : '自动刷新 5s'}
              </Typography.Text>
              <Switch size="small" checked={autoRefresh} onChange={setAutoRefresh} />
            </Space>
            <Button icon={<ReloadOutlined spin={loading} />} onClick={() => void load()}>
              {isEn ? 'Reload' : '刷新'}
            </Button>
          </Space>
        }
      />

      {error && <Alert type="error" showIcon message={error} />}

      <Tabs
        defaultActiveKey="running"
        items={[
          {
            key: 'running',
            label: `${isEn ? 'Running Builds' : '运行中构建'} (${runningBuilds.length})`,
            children: (
              <Table
                rowKey={(r) => `${r.nodeName}-${r.executorNum}-${r.buildNumber}`}
                loading={loading}
                dataSource={runningBuilds}
                columns={runningColumns}
                scroll={{ x: 780 }}
                pagination={false}
              />
            ),
          },
          {
            key: 'queue',
            label: `${isEn ? 'Build Queue' : '构建队列'} (${queueItems.length})`,
            children: (
              <Table
                rowKey="id"
                loading={loading}
                dataSource={queueItems}
                columns={queueColumns}
                scroll={{ x: 900 }}
                pagination={false}
              />
            ),
          },
        ]}
      />
    </Flex>
  );
};
