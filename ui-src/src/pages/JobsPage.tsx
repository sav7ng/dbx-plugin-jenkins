import React, { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Breadcrumb,
  Button,
  Flex,
  Input,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  BranchesOutlined,
  CheckCircleOutlined,
  CodeOutlined,
  EyeOutlined,
  FolderOpenOutlined,
  HomeOutlined,
  PlayCircleOutlined,
  SearchOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { invokeRPC } from '../bridge/dbx';
import { FilterToolbar } from '../components/FilterToolbar';
import { JobDetailDrawer } from '../components/JobDetailDrawer';
import { PageHeader } from '../components/PageHeader';
import { BuildStatusTag } from '../components/StatusTag';
import { TableActionButton, TableActionGroup } from '../components/TableActionButton';
import { TriggerBuildModal } from '../components/TriggerBuildModal';
import { useWorkbench } from '../context/WorkbenchContext';
import { SPACE } from '../theme/theme';
import type { JobListResult, JobSummary } from '../types/jenkins';
import { formatDuration, formatTimeAgo } from '../utils/format';

export const JobsPage: React.FC = () => {
  const {
    connectionId,
    locale,
    refreshTick,
    views,
    pendingJobFilter,
    setPendingJobFilter,
    openBuildConsole,
  } = useWorkbench();
  const isEn = locale === 'en';

  const [view, setView] = useState('All');
  const [folderPath, setFolderPath] = useState('');
  const [keyword, setKeyword] = useState('');
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [kindFilter, setKindFilter] = useState('ALL');
  const [recursive, setRecursive] = useState(false);

  const [loading, setLoading] = useState(false);
  const [items, setItems] = useState<JobSummary[]>([]);
  const [truncated, setTruncated] = useState(false);
  const [error, setError] = useState('');

  const [triggerTarget, setTriggerTarget] = useState<string | null>(null);
  const [detailTarget, setDetailTarget] = useState<string | null>(null);

  useEffect(() => {
    if (!pendingJobFilter) return;
    if (pendingJobFilter.folderPath !== undefined) setFolderPath(pendingJobFilter.folderPath);
    if (pendingJobFilter.view) setView(pendingJobFilter.view);
    if (pendingJobFilter.status) setStatusFilter(pendingJobFilter.status);
    if (pendingJobFilter.keyword !== undefined) setKeyword(pendingJobFilter.keyword);
    if (pendingJobFilter.recursive !== undefined) setRecursive(pendingJobFilter.recursive);
    setPendingJobFilter(null);
  }, [pendingJobFilter, setPendingJobFilter]);

  const loadJobs = useCallback(async () => {
    if (!connectionId) return;
    setLoading(true);
    setError('');
    try {
      const res = await invokeRPC<JobListResult>('jenkins/jobs/list', {
        connectionId,
        view: folderPath ? '' : view,
        folderPath,
        keyword,
        status: statusFilter,
        kind: kindFilter,
        recursive,
        maxDepth: 3,
      });
      setItems(res.items || []);
      setTruncated(Boolean(res.truncated));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [connectionId, view, folderPath, keyword, statusFilter, kindFilter, recursive]);

  useEffect(() => {
    if (connectionId) {
      void loadJobs();
    }
  }, [connectionId, refreshTick, loadJobs]);

  const handleToggleEnabled = async (job: JobSummary) => {
    try {
      const isDisabled = job.status === 'DISABLED';
      await invokeRPC(isDisabled ? 'jenkins/jobs/enable' : 'jenkins/jobs/disable', {
        connectionId,
        fullName: job.fullName,
      });
      message.success(isDisabled ? (isEn ? 'Job enabled' : '任务已启用') : (isEn ? 'Job disabled' : '任务已禁用'));
      void loadJobs();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const folderSegments = folderPath ? folderPath.split('/').filter(Boolean) : [];

  const columns: ColumnsType<JobSummary> = [
    {
      title: isEn ? 'Name / Path' : '任务名称 / 路径',
      dataIndex: 'fullName',
      width: 300,
      ellipsis: true,
      render: (_, r) => {
        const isDir = r.kind === 'folder' || r.kind === 'multibranch';
        const icon = r.kind === 'multibranch' ? (
          <BranchesOutlined style={{ color: '#2563eb' }} />
        ) : isDir ? (
          <FolderOpenOutlined style={{ color: '#f59e0b' }} />
        ) : null;
        return (
          <Flex align="center" gap={6} style={{ minWidth: 0 }}>
            {icon}
            <Tooltip title={r.fullName}>
              <Typography.Link
                className="mono-text"
                ellipsis
                onClick={() => {
                  if (isDir) {
                    setFolderPath(r.fullName);
                    setRecursive(false);
                  } else {
                    setDetailTarget(r.fullName);
                  }
                }}
              >
                {recursive || folderSegments.length === 0 ? r.fullName : r.name}
              </Typography.Link>
            </Tooltip>
          </Flex>
        );
      },
    },
    {
      title: isEn ? 'Status' : '状态',
      dataIndex: 'status',
      width: 110,
      render: (v, r) => (
        <Space size={4}>
          <BuildStatusTag status={v} locale={locale} />
          {r.inQueue && <Tag color="warning">{isEn ? 'Q' : '排'}</Tag>}
        </Space>
      ),
    },
    {
      title: isEn ? 'Kind' : '类型',
      dataIndex: 'kind',
      width: 110,
      render: (v) => <Tag>{v}</Tag>,
    },
    {
      title: isEn ? 'Health' : '健康度',
      dataIndex: 'healthScore',
      width: 86,
      render: (v, r) => (
        r.kind === 'folder' || r.kind === 'multibranch'
          ? <Typography.Text type="secondary">-</Typography.Text>
          : <span className="tabular-nums">{`${v ?? 0}%`}</span>
      ),
    },
    {
      title: isEn ? 'Last Build' : '最近构建',
      width: 180,
      render: (_, r) => {
        if (!r.lastBuild) return <Typography.Text type="secondary">-</Typography.Text>;
        return (
          <Flex vertical gap={1}>
            <Typography.Link
              className="mono-text tabular-nums"
              style={{ fontSize: 12 }}
              onClick={() => openBuildConsole(r.fullName, r.lastBuild!.number)}
            >
              {`#${r.lastBuild.number} · ${formatTimeAgo(r.lastBuild.timestamp, isEn)}`}
            </Typography.Link>
            <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11 }}>
              {formatDuration(r.lastBuild.duration, isEn)}
            </Typography.Text>
          </Flex>
        );
      },
    },
    {
      title: isEn ? 'Actions' : '操作',
      width: 210,
      fixed: 'right',
      render: (_, r) => {
        const isDir = r.kind === 'folder' || r.kind === 'multibranch';
        if (isDir) {
          return (
            <TableActionGroup>
              <TableActionButton
                icon={<FolderOpenOutlined />}
                label={isEn ? 'Open' : '进入'}
                tone="primary"
                onClick={() => {
                  setFolderPath(r.fullName);
                  setRecursive(false);
                }}
              />
            </TableActionGroup>
          );
        }
        const isDisabled = r.status === 'DISABLED';
        return (
          <TableActionGroup>
            <TableActionButton
              icon={<PlayCircleOutlined />}
              tooltip={isEn ? 'Trigger Build' : '触发构建'}
              tone="success"
              disabled={isDisabled || !r.buildable}
              onClick={() => setTriggerTarget(r.fullName)}
            />
            <TableActionButton
              icon={<EyeOutlined />}
              tooltip={isEn ? 'Details & History' : '详情与历史'}
              tone="primary"
              onClick={() => setDetailTarget(r.fullName)}
            />
            <TableActionButton
              icon={<CodeOutlined />}
              tooltip={isEn ? 'Latest Console Log' : '查看最新日志'}
              disabled={!r.lastBuild?.number}
              onClick={() => r.lastBuild?.number && openBuildConsole(r.fullName, r.lastBuild.number)}
            />
            <Popconfirm
              title={
                isDisabled
                  ? (isEn ? 'Enable this job?' : '确认启用该任务？')
                  : (isEn ? 'Disable this job?' : '确认禁用该任务？')
              }
              onConfirm={() => void handleToggleEnabled(r)}
            >
              <TableActionButton
                icon={isDisabled ? <CheckCircleOutlined /> : <StopOutlined />}
                tooltip={isDisabled ? (isEn ? 'Enable' : '启用') : (isEn ? 'Disable' : '禁用')}
                tone={isDisabled ? 'success' : 'warning'}
              />
            </Popconfirm>
          </TableActionGroup>
        );
      },
    },
  ];

  const viewOptions = [
    { label: isEn ? 'All' : '全部视图', value: 'All' },
    ...views.filter((v) => v.name.toLowerCase() !== 'all').map((v) => ({ label: v.name, value: v.name })),
  ];

  return (
    <Flex vertical gap={SPACE.sm}>
      <PageHeader
        title={isEn ? 'Jobs & Folders' : '任务与流水线'}
        subtitle={isEn ? 'Browse folders & multibranch pipelines, trigger parameterized builds, and inspect console logs.' : '支持 Folder / Multibranch 嵌套浏览、有界递归搜索、参数化构建与历史日志排障。'}
        tags={<Tag className="tabular-nums">{`${items.length}`}</Tag>}
      />

      <FilterToolbar>
        {!folderPath && (
          <Select
            style={{ width: 150 }}
            value={view}
            options={viewOptions}
            onChange={(v) => setView(v)}
          />
        )}
        <Input
          allowClear
          style={{ width: 220 }}
          prefix={<SearchOutlined />}
          placeholder={isEn ? 'Filter by name or path...' : '搜索任务名 / 路径 / 描述...'}
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
        />
        <Select
          style={{ width: 130 }}
          value={statusFilter}
          onChange={setStatusFilter}
          options={[
            { label: isEn ? 'All status' : '全部状态', value: 'ALL' },
            { label: isEn ? 'Success' : '成功', value: 'SUCCESS' },
            { label: isEn ? 'Failure' : '失败', value: 'FAILURE' },
            { label: isEn ? 'Unstable' : '不稳定', value: 'UNSTABLE' },
            { label: isEn ? 'Running' : '构建中', value: 'BUILDING' },
            { label: isEn ? 'Disabled' : '已禁用', value: 'DISABLED' },
            { label: isEn ? 'Folder' : '文件夹', value: 'FOLDER' },
          ]}
        />
        <Select
          style={{ width: 130 }}
          value={kindFilter}
          onChange={setKindFilter}
          options={[
            { label: isEn ? 'All kinds' : '全部类型', value: 'ALL' },
            { label: 'Pipeline', value: 'pipeline' },
            { label: 'Freestyle', value: 'freestyle' },
            { label: 'Folder', value: 'folder' },
            { label: 'Multibranch', value: 'multibranch' },
          ]}
        />
        <Space size={6} style={{ marginLeft: 4 }}>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {isEn ? 'Recursive (depth≤3)' : '递归子目录（深度≤3）'}
          </Typography.Text>
          <Switch size="small" checked={recursive} onChange={setRecursive} />
        </Space>
        <Button onClick={() => void loadJobs()}>{isEn ? 'Search' : '查询'}</Button>
      </FilterToolbar>

      <Flex align="center" justify="space-between">
        <Breadcrumb
          items={[
            {
              title: (
                <a onClick={() => setFolderPath('')}>
                  <HomeOutlined /> {isEn ? 'Root' : '根目录'}
                </a>
              ),
            },
            ...folderSegments.map((seg, i) => {
              const target = folderSegments.slice(0, i + 1).join('/');
              return {
                title: <a onClick={() => setFolderPath(target)}>{seg}</a>,
              };
            }),
          ]}
        />
        {truncated && (
          <Tag color="warning">
            {isEn ? 'Results capped at 500 items' : '结果已截断至 500 条，请缩小筛选范围'}
          </Tag>
        )}
      </Flex>

      {error && <Alert type="error" showIcon message={error} />}

      <Table
        rowKey="fullName"
        loading={loading}
        dataSource={items}
        columns={columns}
        scroll={{ x: 996 }}
        pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (tot) => (isEn ? `${tot} items` : `共 ${tot} 项`) }}
      />

      <TriggerBuildModal
        open={Boolean(triggerTarget)}
        fullName={triggerTarget}
        onClose={() => setTriggerTarget(null)}
        onTriggered={() => void loadJobs()}
      />

      <JobDetailDrawer
        open={Boolean(detailTarget)}
        fullName={detailTarget}
        onClose={() => setDetailTarget(null)}
        onTrigger={(fn) => setTriggerTarget(fn)}
        onUpdated={() => void loadJobs()}
      />
    </Flex>
  );
};
