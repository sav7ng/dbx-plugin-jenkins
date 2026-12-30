import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Flex,
  Input,
  Modal,
  Popconfirm,
  Progress,
  Segmented,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { CheckCircleOutlined, PauseCircleOutlined, SearchOutlined } from '@ant-design/icons';
import { invokeRPC } from '../bridge/dbx';
import { FilterToolbar } from '../components/FilterToolbar';
import { PageHeader } from '../components/PageHeader';
import { TableActionButton, TableActionGroup } from '../components/TableActionButton';
import { useWorkbench } from '../context/WorkbenchContext';
import { SPACE } from '../theme/theme';
import type { NodeInfo } from '../types/jenkins';

export const NodesPage: React.FC = () => {
  const { connectionId, locale, refreshTick, openBuildConsole } = useWorkbench();
  const isEn = locale === 'en';
  const [loading, setLoading] = useState(false);
  const [nodes, setNodes] = useState<NodeInfo[]>([]);
  const [error, setError] = useState('');
  const [keyword, setKeyword] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | 'online' | 'offline'>('all');

  const [offlineTarget, setOfflineTarget] = useState<NodeInfo | null>(null);
  const [offlineReason, setOfflineReason] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    if (!connectionId) return;
    setLoading(true);
    setError('');
    try {
      const res = await invokeRPC<{ items: NodeInfo[] }>('jenkins/nodes/list', { connectionId });
      setNodes(res.items || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [connectionId]);

  useEffect(() => {
    if (connectionId) void load();
  }, [connectionId, refreshTick, load]);

  const handleBringOnline = async (node: NodeInfo) => {
    try {
      await invokeRPC('jenkins/nodes/toggleOffline', {
        connectionId,
        nodeName: node.nodeName,
        offline: false,
      });
      message.success(isEn ? 'Node brought back online' : '节点已恢复上线');
      void load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleConfirmOffline = async () => {
    if (!offlineTarget) return;
    setSubmitting(true);
    try {
      await invokeRPC('jenkins/nodes/toggleOffline', {
        connectionId,
        nodeName: offlineTarget.nodeName,
        offline: true,
        offlineMessage: offlineReason.trim() || (isEn ? 'Maintenance via DBX' : '通过 DBX 临时维护下线'),
      });
      message.success(isEn ? 'Node marked temporarily offline' : '节点已标记为临时下线');
      setOfflineTarget(null);
      setOfflineReason('');
      void load();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    } finally {
      setSubmitting(false);
    }
  };

  const columns: ColumnsType<NodeInfo> = [
    {
      title: isEn ? 'Node' : '节点名称',
      dataIndex: 'displayName',
      width: 210,
      ellipsis: true,
      render: (v, r) => (
        <Flex vertical gap={1}>
          <Typography.Text strong className="mono-text">{v}</Typography.Text>
          {r.architecture && <Typography.Text type="secondary" style={{ fontSize: 11 }}>{r.architecture}</Typography.Text>}
        </Flex>
      ),
    },
    {
      title: isEn ? 'Status' : '状态',
      width: 140,
      render: (_, r) => {
        if (r.temporarilyOffline) return <Tag color="warning">{isEn ? 'Temp Offline' : '临时下线'}</Tag>;
        if (r.offline) return <Tag color="error">{isEn ? 'Offline' : '离线'}</Tag>;
        return <Tag color="success">{isEn ? 'Online' : '在线'}</Tag>;
      },
    },
    {
      title: isEn ? 'Executors' : '执行器负载',
      width: 180,
      render: (_, r) => {
        const pct = r.numExecutors > 0 ? Math.round((r.busyExecutors / r.numExecutors) * 100) : 0;
        return (
          <Flex vertical gap={2}>
            <span className="tabular-nums" style={{ fontSize: 12 }}>
              {`${r.busyExecutors} / ${r.numExecutors} (${isEn ? `${r.freeExecutors} free` : `空闲 ${r.freeExecutors}`})`}
            </span>
            <Progress percent={r.offline ? 0 : pct} size="small" showInfo={false} />
          </Flex>
        );
      },
    },
    {
      title: isEn ? 'Labels' : '标签',
      dataIndex: 'labels',
      width: 220,
      render: (labels: string[]) => (
        <Space size={[4, 4]} wrap>
          {labels?.length ? labels.map((lb) => <Tag key={lb}>{lb}</Tag>) : <Typography.Text type="secondary">-</Typography.Text>}
        </Space>
      ),
    },
    {
      title: isEn ? 'Disk / Mem' : '磁盘 / 内存',
      width: 140,
      render: (_, r) => (
        <Flex vertical gap={1} className="tabular-nums" style={{ fontSize: 12 }}>
          <span>{r.diskSpaceGb ? `${r.diskSpaceGb} GB` : '-'}</span>
          <Typography.Text type="secondary" style={{ fontSize: 11 }}>
            {r.freeMemoryMb ? `${r.freeMemoryMb} MB free` : '-'}
          </Typography.Text>
        </Flex>
      ),
    },
    {
      title: isEn ? 'Actions' : '操作',
      width: 140,
      fixed: 'right',
      render: (_, r) => (
        <TableActionGroup>
          {r.temporarilyOffline ? (
            <Popconfirm
              title={isEn ? 'Bring this node back online?' : '确认恢复该节点上线？'}
              onConfirm={() => void handleBringOnline(r)}
            >
              <TableActionButton
                icon={<CheckCircleOutlined />}
                label={isEn ? 'Online' : '恢复上线'}
                tone="success"
              />
            </Popconfirm>
          ) : (
            <TableActionButton
              icon={<PauseCircleOutlined />}
              label={isEn ? 'Offline' : '临时下线'}
              tone="warning"
              onClick={() => {
                setOfflineTarget(r);
                setOfflineReason('');
              }}
            />
          )}
        </TableActionGroup>
      ),
    },
  ];

  const filteredNodes = useMemo(() => {
    const q = keyword.trim().toLowerCase();
    return nodes.filter((n) => {
      if (statusFilter === 'online' && n.offline) return false;
      if (statusFilter === 'offline' && !n.offline) return false;
      if (!q) return true;
      return (
        n.displayName.toLowerCase().includes(q) ||
        (n.labels || []).some((lb) => lb.toLowerCase().includes(q)) ||
        (n.architecture || '').toLowerCase().includes(q)
      );
    });
  }, [nodes, keyword, statusFilter]);

  return (
    <Flex vertical gap={SPACE.sm}>
      <PageHeader
        title={isEn ? 'Nodes & Executors' : '节点与执行器'}
        subtitle={isEn ? 'Monitor build agent health, executor utilization, disk/memory metrics, and maintenance state.' : '查看所有构建节点在线状态、执行器占用、标签与资源监控，支持带原因临时下线/恢复上线。'}
        tags={<Tag className="tabular-nums">{`${filteredNodes.length} / ${nodes.length}`}</Tag>}
      />

      <FilterToolbar>
        <Input
          allowClear
          style={{ width: 220 }}
          prefix={<SearchOutlined />}
          placeholder={isEn ? 'Filter by node or label...' : '搜索节点名 / 标签 / 架构...'}
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
        />
        <Segmented
          value={statusFilter}
          onChange={(v) => setStatusFilter(v as 'all' | 'online' | 'offline')}
          options={[
            { label: isEn ? 'All' : '全部', value: 'all' },
            { label: isEn ? 'Online' : '在线', value: 'online' },
            { label: isEn ? 'Offline' : '离线', value: 'offline' },
          ]}
        />
      </FilterToolbar>

      {error && <Alert type="error" showIcon message={error} />}

      <Table
        size="middle"
        rowKey="displayName"
        loading={loading}
        dataSource={filteredNodes}
        columns={columns}
        scroll={{ x: 1030 }}
        pagination={false}
        expandable={{
          expandedRowRender: (r) => {
            const active = [
              ...(r.oneOffExecutors || []).filter((e) => !e.idle && (e.buildFullName || e.buildDisplay)),
              ...(r.executors || []).filter((e) => !e.idle && (e.buildFullName || e.buildDisplay)),
            ];
            return (
              <Flex vertical gap={6}>
                {r.offlineCauseReason && (
                  <Typography.Text type="warning">
                    {`${isEn ? 'Offline reason: ' : '下线原因：'}${r.offlineCauseReason}`}
                  </Typography.Text>
                )}
                {r.description && <Typography.Text type="secondary">{r.description}</Typography.Text>}
                {active.length > 0 ? (
                  <Space wrap size={6}>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {isEn ? 'Active:' : '运行中：'}
                    </Typography.Text>
                    {active.map((ex, idx) => (
                      <Typography.Link
                        key={`${ex.oneOff ? 'oo' : 'ex'}-${ex.number}-${idx}`}
                        className="mono-text"
                        style={{ fontSize: 12 }}
                        onClick={() => ex.buildFullName && ex.buildNumber && openBuildConsole(ex.buildFullName, ex.buildNumber)}
                      >
                        {`${ex.buildDisplay || `${ex.buildFullName} #${ex.buildNumber}`}${ex.isPart ? ' (part)' : ''}`}
                      </Typography.Link>
                    ))}
                  </Space>
                ) : (
                  <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                    {isEn ? 'All executors are idle.' : '当前所有执行器空闲。'}
                  </Typography.Text>
                )}
              </Flex>
            );
          },
        }}
      />

      <Modal
        open={Boolean(offlineTarget)}
        onCancel={() => setOfflineTarget(null)}
        onOk={() => void handleConfirmOffline()}
        confirmLoading={submitting}
        okText={isEn ? 'Mark Offline' : '确认临时下线'}
        cancelText={isEn ? 'Cancel' : '取消'}
        title={isEn ? `Mark Node Offline: ${offlineTarget?.displayName ?? ''}` : `临时下线节点：${offlineTarget?.displayName ?? ''}`}
      >
        <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
          {isEn
            ? 'Provide a maintenance reason shown in Jenkins.'
            : '请输入维护原因（将同步显示在 Jenkins 节点页面）：'}
        </Typography.Text>
        <Input.TextArea
          rows={3}
          value={offlineReason}
          onChange={(e) => setOfflineReason(e.target.value)}
          placeholder={isEn ? 'e.g. Scheduled OS patching' : '例如：例行发布维护 / 磁盘扩容'}
        />
      </Modal>
    </Flex>
  );
};
