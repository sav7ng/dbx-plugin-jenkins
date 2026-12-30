import React, { useCallback, useEffect, useState } from 'react';
import { Alert, Card, Col, Empty, Flex, Row, Segmented, Space, Spin, Tag, Tooltip, Typography } from 'antd';
import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  ClusterOutlined,
  DesktopOutlined,
  ProjectOutlined,
  SyncOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import { useNavigate } from 'react-router-dom';
import { invokeRPC } from '../bridge/dbx';
import { JobStatusDonut, NodeUtilizationChart } from '../components/DashboardCharts';
import { KpiCard } from '../components/KpiCard';
import { BuildStatusTag } from '../components/StatusTag';
import { useWorkbench } from '../context/WorkbenchContext';
import { SPACE } from '../theme/theme';
import type { DashboardOverview } from '../types/jenkins';
import {
  DASHBOARD_CACHE_KEY,
  isValidCacheEntry,
  readDashboardMemCache,
  writeDashboardMemCache,
} from '../utils/dashboardCache';
import { formatTimeAgo } from '../utils/format';

export const DashboardPage: React.FC = () => {
  const {
    connectionId,
    locale,
    refreshTick,
    status,
    setPendingJobFilter,
    openBuildConsole,
    remember,
    recall,
  } = useWorkbench();
  const isEn = locale === 'en';
  const navigate = useNavigate();

  const [overview, setOverview] = useState<DashboardOverview | null>(() => readDashboardMemCache(connectionId)?.overview ?? null);
  const [cachedAt, setCachedAt] = useState<number | null>(() => readDashboardMemCache(connectionId)?.updatedAt ?? null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [nodeFilter, setNodeFilter] = useState<'all' | 'online' | 'offline'>('all');

  useEffect(() => {
    if (!connectionId) return;
    const mem = readDashboardMemCache(connectionId);
    if (mem) {
      setOverview(mem.overview);
      setCachedAt(mem.updatedAt);
      return;
    }
    void recall(DASHBOARD_CACHE_KEY).then((raw) => {
      if (isValidCacheEntry(raw)) {
        writeDashboardMemCache(connectionId, raw);
        setOverview((prev) => prev ?? raw.overview);
        setCachedAt((prev) => prev ?? raw.updatedAt);
      }
    });
  }, [connectionId, recall]);

  const fetchOverview = useCallback(async () => {
    if (!connectionId) return;
    setLoading(true);
    setError('');
    try {
      const data = await invokeRPC<DashboardOverview>('jenkins/dashboard/overview', { connectionId });
      const now = Date.now();
      setOverview(data);
      setCachedAt(now);
      writeDashboardMemCache(connectionId, { overview: data, updatedAt: now });
      void remember(DASHBOARD_CACHE_KEY, { overview: data, updatedAt: now });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [connectionId, remember]);

  useEffect(() => {
    if (connectionId) {
      void fetchOverview();
    }
  }, [connectionId, refreshTick, fetchOverview]);

  const jc = overview?.jobCounts;
  const nc = overview?.nodeCounts;
  const visibleNodes = (overview?.nodes || []).filter((n) => {
    if (nodeFilter === 'online') return !n.offline;
    if (nodeFilter === 'offline') return n.offline;
    return true;
  });

  const handleJumpStatus = (jobStatus: string) => {
    setPendingJobFilter({ status: jobStatus, recursive: true });
    navigate('/jobs');
  };

  return (
    <Flex vertical gap={SPACE.sm}>
      <div className="jk-greeting-banner">
        <Flex justify="space-between" align="flex-end" wrap gap={12}>
          <div>
            <Space align="center" size={10} wrap>
              <h1 className="jk-hero-title">{isEn ? 'Jenkins Overview' : 'Jenkins 集群概览'}</h1>
              {overview?.controller?.jenkinsVersion && (
                <Tag color="blue" className="tabular-nums">{`Jenkins ${overview.controller.jenkinsVersion}`}</Tag>
              )}
              {overview?.controller?.quietingDown && (
                <Tag color="warning" icon={<WarningOutlined />}>
                  {isEn ? 'Quieting Down' : '准备停机维护'}
                </Tag>
              )}
            </Space>
            <Typography.Text type="secondary" style={{ fontSize: 13 }}>
              {status?.baseUrl || (isEn ? 'Connected to Jenkins Controller' : '已连接 Jenkins 控制器')}
            </Typography.Text>
          </div>
          {cachedAt && (
            <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11 }}>
              {loading
                ? (isEn ? 'Refreshing...' : '刷新中...')
                : (isEn ? `Cached ${dayjs(cachedAt).format('HH:mm:ss')}` : `缓存于 ${dayjs(cachedAt).format('HH:mm:ss')}`)}
            </Typography.Text>
          )}
        </Flex>
      </div>

      {error && <Alert type="error" showIcon message={error} />}
      {overview?.partialErrors && overview.partialErrors.length > 0 && (
        <Alert
          type="warning"
          showIcon
          message={isEn ? 'Some sections could not be loaded (check RBAC permissions)' : '部分模块因权限或网络限制未能加载'}
          description={overview.partialErrors.join(' · ')}
        />
      )}

      {!overview && loading ? (
        <div style={{ textAlign: 'center', padding: 64 }}><Spin /></div>
      ) : (
        <>
          <Row gutter={[SPACE.sm, SPACE.sm]}>
            <Col xs={24} sm={12} lg={6}>
              <KpiCard
                label={isEn ? 'Total Jobs' : '任务总数'}
                value={jc?.total ?? 0}
                hint={
                  jc
                    ? (isEn ? `${jc.failure} failing · ${jc.folders} folders` : `失败 ${jc.failure} · 文件夹 ${jc.folders}`)
                    : undefined
                }
                icon={<ProjectOutlined />}
                accent={jc && jc.failure > 0 ? '#ef4444' : '#2563eb'}
                onClick={() => navigate('/jobs')}
              />
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <KpiCard
                label={isEn ? 'Online Nodes' : '在线节点'}
                value={nc?.onlineNodes ?? 0}
                suffix={`/ ${nc?.totalNodes ?? 0}`}
                hint={
                  nc
                    ? (isEn ? `Executors: ${nc.busyExecutors} busy / ${nc.freeExecutors} free` : `执行器：忙 ${nc.busyExecutors} / 空闲 ${nc.freeExecutors}`)
                    : undefined
                }
                icon={<ClusterOutlined />}
                accent="#10b981"
                onClick={() => navigate('/nodes')}
              />
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <KpiCard
                label={isEn ? 'Build Queue' : '排队构建'}
                value={overview?.queueCount ?? 0}
                hint={isEn ? 'Waiting for executor slot' : '正在等待空闲执行器'}
                icon={<ClockCircleOutlined />}
                accent="#f59e0b"
                onClick={() => navigate('/builds')}
              />
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <KpiCard
                label={isEn ? 'Running Builds' : '运行中构建'}
                value={overview?.runningBuilds?.length ?? 0}
                hint={isEn ? 'Click to track live logs' : '点击追踪实时日志'}
                icon={<SyncOutlined spin={Boolean(overview?.runningBuilds?.length)} />}
                accent="#3b82f6"
                onClick={() => navigate('/builds')}
              />
            </Col>
          </Row>

          <Row gutter={[SPACE.sm, SPACE.sm]}>
            <Col xs={24} lg={10}>
              <Card
                size="small"
                title={isEn ? 'Job Status Distribution' : '任务状态分布'}
                extra={
                  jc && jc.total > 0 ? (
                    <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11.5 }}>
                      {isEn
                        ? `Success ${Math.round((jc.success / jc.total) * 100)}%`
                        : `成功率 ${Math.round((jc.success / jc.total) * 100)}%`}
                    </Typography.Text>
                  ) : null
                }
                styles={{ body: { padding: '14px 16px', display: 'flex', alignItems: 'center', minHeight: 146 } }}
                bordered
                style={{ height: '100%' }}
              >
                <JobStatusDonut
                  counts={jc || { total: 0, success: 0, failure: 0, unstable: 0, aborted: 0, building: 0, disabled: 0, notBuilt: 0, folders: 0 }}
                  locale={locale}
                  onSelectStatus={handleJumpStatus}
                />
              </Card>
            </Col>
            <Col xs={24} lg={14}>
              <Card
                size="small"
                title={isEn ? 'Node Executor Utilization' : '节点执行器负载'}
                extra={
                  nc && nc.totalExecutors > 0 ? (
                    <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11.5 }}>
                      {isEn
                        ? `Total ${nc.busyExecutors}/${nc.totalExecutors} (${Math.round((nc.busyExecutors / nc.totalExecutors) * 100)}%)`
                        : `总负载 ${nc.busyExecutors}/${nc.totalExecutors} (${Math.round((nc.busyExecutors / nc.totalExecutors) * 100)}%)`}
                    </Typography.Text>
                  ) : null
                }
                styles={{ body: { padding: '12px 14px', minHeight: 146, display: 'flex', alignItems: 'center' } }}
                bordered
                style={{ height: '100%' }}
              >
                <NodeUtilizationChart
                  nodes={overview?.nodes || []}
                  locale={locale}
                  onSelectNode={() => navigate('/nodes')}
                />
              </Card>
            </Col>
          </Row>

          <Card
            title={isEn ? `Build Agents (${overview?.nodes?.length ?? 0})` : `构建节点集群（${overview?.nodes?.length ?? 0}）`}
            extra={
              <Segmented
                size="small"
                value={nodeFilter}
                onChange={(v) => setNodeFilter(v as 'all' | 'online' | 'offline')}
                options={[
                  { label: isEn ? 'All' : '全部', value: 'all' },
                  { label: isEn ? 'Online' : '在线', value: 'online' },
                  { label: isEn ? 'Offline' : '离线', value: 'offline' },
                ]}
              />
            }
            bordered
          >
            {visibleNodes.length === 0 ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No matching nodes' : '暂无匹配节点'} />
            ) : (
              <div className="jk-node-grid">
                {visibleNodes.map((n) => (
                  <Tooltip
                    key={n.displayName}
                    title={n.offline ? (n.offlineCauseReason || (isEn ? 'Offline' : '离线')) : (n.labels.join(', ') || n.architecture || n.displayName)}
                  >
                    <button
                      type="button"
                      className={`jk-node-tile ${n.offline ? 'jk-node-tile--offline' : 'jk-node-tile--online'}`}
                      onClick={() => navigate('/nodes')}
                    >
                      <DesktopOutlined className="jk-node-tile-icon" />
                      <div className="jk-node-tile-title">{n.displayName}</div>
                      <div className="jk-node-tile-metrics tabular-nums">
                        <span className={n.offline ? 'jk-node-status--offline' : 'jk-node-status--online'}>
                          {n.offline ? (isEn ? 'OFFLINE' : '离线') : (isEn ? 'ONLINE' : '在线')}
                        </span>
                        <span>{`${n.busyExecutors}/${n.numExecutors} exec`}</span>
                      </div>
                      <div className="jk-node-tile-labels">
                        {n.labels.length ? n.labels.join(' · ') : (isEn ? 'No labels' : '无标签')}
                      </div>
                    </button>
                  </Tooltip>
                ))}
              </div>
            )}
          </Card>

          <Row gutter={[SPACE.sm, SPACE.sm]}>
            <Col xs={24} lg={12}>
              <Card title={isEn ? 'Active Running Builds' : '正在运行的构建'} bordered style={{ height: '100%' }}>
                {overview?.runningBuilds?.length ? (
                  <Flex vertical gap={8}>
                    {overview.runningBuilds.slice(0, 8).map((rb, idx) => (
                      <button
                        key={`${rb.nodeName}-${rb.executorNum}-${idx}`}
                        type="button"
                        className="jk-list-row"
                        disabled={!rb.buildFullName || !rb.buildNumber}
                        onClick={() => {
                          if (rb.buildFullName && rb.buildNumber) {
                            openBuildConsole(rb.buildFullName, rb.buildNumber);
                          }
                        }}
                      >
                        <div style={{ minWidth: 0, flex: 1 }}>
                          <Typography.Text strong className="mono-text" ellipsis style={{ display: 'block', fontSize: 12 }}>
                            {rb.buildDisplay || `${rb.buildFullName} #${rb.buildNumber}`}
                          </Typography.Text>
                          <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                            {`${rb.nodeName} · #${rb.executorNum}`}
                          </Typography.Text>
                        </div>
                        <Tag color="processing" className="tabular-nums" style={{ marginInlineEnd: 0 }}>
                          {rb.progress >= 0 ? `${rb.progress}%` : (isEn ? 'Running' : '运行中')}
                        </Tag>
                      </button>
                    ))}
                  </Flex>
                ) : (
                  <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No builds currently running' : '当前无运行中的构建'} />
                )}
              </Card>
            </Col>

            <Col xs={24} lg={12}>
              <Card title={isEn ? 'Recent Failed / Unstable Jobs' : '近期失败 / 不稳定任务'} bordered style={{ height: '100%' }}>
                {overview?.recentFailed?.length ? (
                  <Flex vertical gap={8}>
                    {overview.recentFailed.slice(0, 8).map((j) => (
                      <button
                        key={j.fullName}
                        type="button"
                        className="jk-list-row"
                        onClick={() => {
                          if (j.lastBuild?.number) {
                            openBuildConsole(j.fullName, j.lastBuild.number);
                          } else {
                            setPendingJobFilter({ keyword: j.name, recursive: true });
                            navigate('/jobs');
                          }
                        }}
                      >
                        <div style={{ minWidth: 0, flex: 1 }}>
                          <Typography.Text strong className="mono-text" ellipsis style={{ display: 'block', fontSize: 12 }}>
                            {j.fullName}
                          </Typography.Text>
                          <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11 }}>
                            {j.lastBuild ? `#${j.lastBuild.number} · ${formatTimeAgo(j.lastBuild.timestamp, isEn)}` : '-'}
                          </Typography.Text>
                        </div>
                        <BuildStatusTag status={j.status} locale={locale} />
                      </button>
                    ))}
                  </Flex>
                ) : (
                  <Flex align="center" justify="center" gap={8} style={{ padding: '24px 0', color: 'var(--jk-text-tertiary)' }}>
                    <CheckCircleOutlined style={{ color: '#10b981' }} />
                    <span>{isEn ? 'All sampled jobs are healthy!' : '当前扫描到的任务全部健康！'}</span>
                  </Flex>
                )}
              </Card>
            </Col>
          </Row>
        </>
      )}
    </Flex>
  );
};
