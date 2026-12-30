import React, { useCallback, useEffect, useState } from 'react';
import { Button, Descriptions, Drawer, Flex, Popconfirm, Space, Spin, Table, Tag, Typography, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  CheckCircleOutlined,
  CodeOutlined,
  PlayCircleOutlined,
  PushpinFilled,
  PushpinOutlined,
  ReloadOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { invokeRPC } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';
import type { BuildSummary, JobDetail, ParameterDef } from '../types/jenkins';
import { formatDuration, formatTimestamp } from '../utils/format';
import { SafeHtml } from './SafeHtml';
import { StageViewMatrix } from './StageViewMatrix';
import { BuildStatusTag } from './StatusTag';
import { TableActionButton, TableActionGroup } from './TableActionButton';

interface JobDetailDrawerProps {
  open: boolean;
  fullName: string | null;
  onClose: () => void;
  onTrigger: (fullName: string) => void;
  onUpdated?: () => void;
}

export const JobDetailDrawer: React.FC<JobDetailDrawerProps> = ({
  open,
  fullName,
  onClose,
  onTrigger,
  onUpdated,
}) => {
  const { connectionId, locale, openBuildConsole, isPinned, togglePin } = useWorkbench();
  const isEn = locale === 'en';
  const jobPinned = fullName ? isPinned('job', fullName) : false;
  const [loading, setLoading] = useState(false);
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [error, setError] = useState('');
  const [stageRefreshKey, setStageRefreshKey] = useState(0);

  const load = useCallback(async () => {
    if (!fullName || !connectionId) return;
    setLoading(true);
    setError('');
    try {
      const res = await invokeRPC<JobDetail>('jenkins/jobs/get', { connectionId, fullName });
      setDetail(res);
      setStageRefreshKey((k) => k + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [fullName, connectionId]);

  useEffect(() => {
    if (open && fullName) {
      void load();
    }
  }, [open, fullName, load]);

  const handleToggleEnabled = async () => {
    if (!detail) return;
    try {
      const method = detail.disabled ? 'jenkins/jobs/enable' : 'jenkins/jobs/disable';
      await invokeRPC(method, { connectionId, fullName: detail.fullName });
      message.success(
        detail.disabled
          ? (isEn ? 'Job enabled' : '任务已启用')
          : (isEn ? 'Job disabled' : '任务已禁用'),
      );
      await load();
      onUpdated?.();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const paramColumns: ColumnsType<ParameterDef> = [
    { title: isEn ? 'Name' : '参数名', dataIndex: 'name', width: 160, render: (v) => <span className="mono-text">{v}</span> },
    { title: isEn ? 'Type' : '类型', dataIndex: 'type', width: 90, render: (v) => <Tag>{v}</Tag> },
    {
      title: isEn ? 'Default' : '默认值',
      dataIndex: 'defaultValue',
      width: 150,
      ellipsis: true,
      render: (v, r) => (r.type === 'password' ? '••••••' : v !== undefined && v !== '' ? String(v) : '-'),
    },
    { title: isEn ? 'Description' : '说明', dataIndex: 'description', ellipsis: true, render: (v) => v || '-' },
  ];

  const buildColumns: ColumnsType<BuildSummary> = [
    {
      title: isEn ? 'Build' : '构建号',
      dataIndex: 'number',
      width: 90,
      render: (n, r) => <span className="mono-text tabular-nums">{r.displayName || `#${n}`}</span>,
    },
    {
      title: isEn ? 'Result' : '状态',
      dataIndex: 'result',
      width: 110,
      render: (v, r) => <BuildStatusTag status={r.building ? 'BUILDING' : v} locale={locale} />,
    },
    {
      title: isEn ? 'Started' : '开始时间',
      dataIndex: 'timestamp',
      width: 165,
      render: (v) => <span className="tabular-nums">{formatTimestamp(v)}</span>,
    },
    {
      title: isEn ? 'Duration' : '耗时',
      dataIndex: 'duration',
      width: 100,
      render: (v) => <span className="tabular-nums">{formatDuration(v, isEn)}</span>,
    },
    {
      title: isEn ? 'Actions' : '操作',
      width: 110,
      render: (_, r) => (
        <TableActionGroup>
          <TableActionButton
            icon={<CodeOutlined />}
            label={isEn ? 'Log' : '日志'}
            tone="primary"
            onClick={() => openBuildConsole(detail?.fullName || fullName || '', r.number)}
          />
        </TableActionGroup>
      ),
    },
  ];

  return (
    <Drawer
      open={open}
      onClose={onClose}
      width="min(1080px, 94vw)"
      destroyOnClose
      title={
        <Space size={8} wrap>
          <span className="mono-text">{fullName || '-'}</span>
          {detail && <BuildStatusTag status={detail.status} locale={locale} />}
        </Space>
      }
      extra={
        <Space size={8}>
          <Button icon={<ReloadOutlined spin={loading} />} onClick={() => void load()} />
          {detail && (
            <Button
              icon={jobPinned ? <PushpinFilled style={{ color: '#d97706' }} /> : <PushpinOutlined />}
              onClick={() => {
                const nowPinned = togglePin({ kind: 'job', key: detail.fullName, label: detail.name || detail.fullName });
                message.success(
                  nowPinned
                    ? (isEn ? 'Pinned job to sidebar' : '已将任务置顶到侧栏')
                    : (isEn ? 'Unpinned job' : '已取消置顶'),
                );
              }}
            >
              {jobPinned ? (isEn ? 'Pinned' : '已置顶') : (isEn ? 'Pin' : '置顶')}
            </Button>
          )}
          {detail && (
            <Popconfirm
              title={
                detail.disabled
                  ? (isEn ? 'Enable this job?' : '确认启用该任务？')
                  : (isEn ? 'Disable this job?' : '确认禁用该任务？禁用后将无法触发新构建。')
              }
              onConfirm={() => void handleToggleEnabled()}
            >
              <Button icon={detail.disabled ? <CheckCircleOutlined /> : <StopOutlined />}>
                {detail.disabled ? (isEn ? 'Enable' : '启用') : (isEn ? 'Disable' : '禁用')}
              </Button>
            </Popconfirm>
          )}
          {detail && !detail.disabled && (
            <Button type="primary" icon={<PlayCircleOutlined />} onClick={() => onTrigger(detail.fullName)}>
              {isEn ? 'Build' : '构建'}
            </Button>
          )}
        </Space>
      }
    >
      {loading && !detail ? (
        <div style={{ textAlign: 'center', padding: 48 }}><Spin /></div>
      ) : error ? (
        <Typography.Text type="danger">{error}</Typography.Text>
      ) : detail ? (
        <Flex vertical gap={20}>
          <Descriptions bordered size="small" column={2}>
            <Descriptions.Item label={isEn ? 'Kind' : '类型'}><Tag>{detail.kind}</Tag></Descriptions.Item>
            <Descriptions.Item label={isEn ? 'Next Build' : '下次构建号'}>
              <span className="mono-text tabular-nums">{`#${detail.nextBuildNumber}`}</span>
            </Descriptions.Item>
            <Descriptions.Item label={isEn ? 'Health' : '健康度'}>
              <span className="tabular-nums">{`${detail.healthScore}%`}</span>
              {detail.healthDesc ? ` · ${detail.healthDesc}` : ''}
            </Descriptions.Item>
            <Descriptions.Item label={isEn ? 'Status' : '可构建'}>
              {detail.inQueue
                ? (isEn ? 'In Queue' : '排队中')
                : detail.buildable
                  ? (isEn ? 'Buildable' : '就绪')
                  : (isEn ? 'Not buildable' : '不可构建')}
            </Descriptions.Item>
          </Descriptions>

          {detail.kind !== 'folder' && detail.kind !== 'multibranch' && (
            <StageViewMatrix fullName={detail.fullName} limit={10} refreshKey={stageRefreshKey} />
          )}

          {detail.description && (
            <div>
              <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                {isEn ? 'Description' : '任务描述'}
              </Typography.Text>
              <div style={{ padding: 12, borderRadius: 8, border: '1px solid var(--jk-border-subtle)', background: 'var(--jk-bg-subcard)' }}>
                <SafeHtml html={detail.description} />
              </div>
            </div>
          )}

          {detail.parameters.length > 0 && (
            <div>
              <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>
                {isEn ? `Parameters (${detail.parameters.length})` : `构建参数（${detail.parameters.length}）`}
              </Typography.Text>
              <Table
                size="small"
                rowKey="name"
                pagination={false}
                dataSource={detail.parameters}
                columns={paramColumns}
                scroll={{ x: 540 }}
              />
            </div>
          )}

          <div>
            <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>
              {isEn ? 'Recent Builds (last 20)' : '近期构建（最近 20 次）'}
            </Typography.Text>
            <Table
              size="small"
              rowKey="number"
              pagination={{ pageSize: 10, size: 'small' }}
              dataSource={detail.builds}
              columns={buildColumns}
              scroll={{ x: 580 }}
            />
          </div>
        </Flex>
      ) : null}
    </Drawer>
  );
};
