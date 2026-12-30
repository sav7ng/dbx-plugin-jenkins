import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Button,
  Descriptions,
  Drawer,
  Empty,
  Flex,
  Input,
  Modal,
  Popconfirm,
  Space,
  Spin,
  Switch,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  CopyOutlined,
  DownloadOutlined,
  LinkOutlined,
  ReloadOutlined,
  SearchOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { copyText, invokeRPC, openExternalUrl } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';
import type { BuildDetail, PipelineRunStages, PipelineStage, ProgressiveLogChunk, StageLogResult } from '../types/jenkins';
import { formatDuration, formatStageDuration, formatTimestamp } from '../utils/format';
import { resolveExternalHref } from '../utils/sanitizeHtml';
import { SafeHtml } from './SafeHtml';
import { BuildStatusTag } from './StatusTag';

interface BuildConsoleDrawerProps {
  open: boolean;
  fullName: string | null;
  number: number | null;
  onClose: () => void;
}

export const BuildConsoleDrawer: React.FC<BuildConsoleDrawerProps> = ({
  open,
  fullName,
  number,
  onClose,
}) => {
  const { connectionId, locale, status } = useWorkbench();
  const isEn = locale === 'en';
  const [detail, setDetail] = useState<BuildDetail | null>(null);
  const [stages, setStages] = useState<PipelineRunStages | null>(null);
  const [logText, setLogText] = useState('');
  const [nextStart, setNextStart] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [autoFollow, setAutoFollow] = useState(true);
  const [loading, setLoading] = useState(false);
  const [logFilter, setLogFilter] = useState('');
  const [error, setError] = useState('');
  const [stageLogModal, setStageLogModal] = useState<{
    stage: PipelineStage;
    loading: boolean;
    log?: StageLogResult;
    error?: string;
  } | null>(null);

  const offsetRef = useRef(0);
  const hasMoreRef = useRef(false);
  const terminalRef = useRef<HTMLPreElement | null>(null);

  const loadMeta = useCallback(async () => {
    if (!fullName || !number || !connectionId) return;
    try {
      const [bd, st] = await Promise.all([
        invokeRPC<BuildDetail>('jenkins/builds/get', { connectionId, fullName, number }),
        invokeRPC<PipelineRunStages>('jenkins/builds/stages', { connectionId, fullName, number }).catch(() => null),
      ]);
      setDetail(bd);
      setStages(st);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, [fullName, number, connectionId]);

  const pullLog = useCallback(async (reset = false) => {
    if (!fullName || !number || !connectionId) return;
    const start = reset ? 0 : offsetRef.current;
    setLoading(true);
    try {
      const chunk = await invokeRPC<ProgressiveLogChunk>('jenkins/builds/log', {
        connectionId,
        fullName,
        number,
        start,
        maxBytes: 262144,
      });
      setError('');
      if (reset) {
        setLogText(chunk.text || '');
      } else if (chunk.text) {
        setLogText((prev) => prev + chunk.text);
      }
      offsetRef.current = chunk.nextStart;
      setNextStart(chunk.nextStart);
      hasMoreRef.current = Boolean(chunk.hasMore);
      setHasMore(Boolean(chunk.hasMore));
      window.requestAnimationFrame(() => {
        if (terminalRef.current && autoFollow) {
          terminalRef.current.scrollTop = terminalRef.current.scrollHeight;
        }
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      hasMoreRef.current = false;
      setHasMore(false);
    } finally {
      setLoading(false);
    }
  }, [fullName, number, connectionId, autoFollow]);

  useEffect(() => {
    if (!open || !fullName || !number) return;
    setDetail(null);
    setStages(null);
    setLogText('');
    setLogFilter('');
    setError('');
    offsetRef.current = 0;
    hasMoreRef.current = true;
    setNextStart(0);
    setHasMore(true);
    setAutoFollow(true);
    void loadMeta();
    void pullLog(true);
  }, [open, fullName, number, loadMeta, pullLog]);

  useEffect(() => {
    if (!open || !fullName || !number || !autoFollow) return;
    const shouldPoll = hasMore || detail?.building;
    if (!shouldPoll) return;
    const timer = window.setInterval(() => {
      void pullLog(false);
      if (detail?.building) {
        void loadMeta();
      }
    }, 2500);
    return () => window.clearInterval(timer);
  }, [open, fullName, number, autoFollow, hasMore, detail?.building, pullLog, loadMeta]);

  const displayedLog = useMemo(() => {
    const q = logFilter.trim().toLowerCase();
    if (!q) return logText;
    return logText
      .split('\n')
      .filter((line) => line.toLowerCase().includes(q))
      .join('\n');
  }, [logText, logFilter]);

  const handleCopy = async () => {
    const ok = await copyText(displayedLog);
    if (ok) message.success(isEn ? 'Log copied' : '日志已复制');
    else message.warning(isEn ? 'Copy failed' : '复制失败');
  };

  const handleDownload = () => {
    if (!fullName || !number) return;
    const blob = new Blob([logText], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${fullName.replace(/\//g, '_')}-${number}.log`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const handleStop = async () => {
    if (!fullName || !number) return;
    try {
      await invokeRPC('jenkins/builds/stop', { connectionId, fullName, number, mode: 'stop' });
      message.success(isEn ? 'Stop signal sent' : '已发送停止构建指令');
      void loadMeta();
      void pullLog(false);
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleOpenArtifact = async (rawUrl?: string) => {
    if (!rawUrl) return;
    const safe = resolveExternalHref(rawUrl, status?.baseUrl);
    if (!safe) {
      message.warning(isEn ? 'Blocked unsafe URL' : '已拦截不安全的链接');
      return;
    }
    const res = await openExternalUrl(safe);
    if (res === 'copied') {
      message.info(isEn ? 'Artifact URL copied' : '产物链接已复制');
    }
  };

  const handleOpenStageLog = async (stage: PipelineStage) => {
    if (!fullName || !number || !stage.id) return;
    setStageLogModal({ stage, loading: true });
    try {
      const res = await invokeRPC<StageLogResult>('jenkins/builds/stageLog', {
        connectionId,
        fullName,
        number,
        stageId: stage.id,
      });
      if (!res.supported) {
        setStageLogModal(null);
        message.info(isEn ? 'Per-stage log is unavailable; see full console below.' : '暂不支持单独查看该阶段日志，请在下方查看完整日志。');
        return;
      }
      setStageLogModal({ stage, loading: false, log: res });
    } catch (err) {
      setStageLogModal({
        stage,
        loading: false,
        error: err instanceof Error ? err.message : String(err),
      });
    }
  };

  const buildProgressPct = detail?.building
    ? Math.max(
        12,
        Math.min(
          94,
          detail.estimatedDuration && detail.estimatedDuration > 0
            ? Math.round((detail.duration / detail.estimatedDuration) * 100)
            : 45,
        ),
      )
    : 0;

  return (
    <Drawer
      open={open}
      onClose={onClose}
      width={860}
      destroyOnClose
      title={
        <Space wrap size={8}>
          <span className="mono-text">{`${fullName || '-'} #${number ?? ''}`}</span>
          {detail && <BuildStatusTag status={detail.building ? 'BUILDING' : detail.result} locale={locale} />}
          {hasMore && <Tag color="processing">{isEn ? 'Streaming' : '增量追尾中'}</Tag>}
        </Space>
      }
      extra={
        <Space size={8}>
          <Space size={4}>
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              {isEn ? 'Follow' : '追尾'}
            </Typography.Text>
            <Switch size="small" checked={autoFollow} onChange={setAutoFollow} />
          </Space>
          <Button icon={<ReloadOutlined spin={loading} />} onClick={() => { void pullLog(false); void loadMeta(); }}>
            {isEn ? 'Pull' : '拉取'}
          </Button>
          <Button icon={<CopyOutlined />} onClick={() => void handleCopy()} disabled={!displayedLog} />
          <Button icon={<DownloadOutlined />} onClick={handleDownload} disabled={!logText} />
          {detail?.building && (
            <Popconfirm
              title={isEn ? 'Stop this running build?' : '确认停止该正在运行的构建？'}
              onConfirm={() => void handleStop()}
            >
              <Button danger icon={<StopOutlined />}>
                {isEn ? 'Stop' : '停止'}
              </Button>
            </Popconfirm>
          )}
        </Space>
      }
    >
      <Flex vertical gap={12}>
        {detail && (
          <Descriptions size="small" bordered column={3}>
            <Descriptions.Item label={isEn ? 'Node' : '执行节点'}>{detail.builtOn || 'built-in'}</Descriptions.Item>
            <Descriptions.Item label={isEn ? 'Duration' : '耗时'}>
              <span className="tabular-nums">{formatDuration(detail.duration, isEn)}</span>
            </Descriptions.Item>
            <Descriptions.Item label={isEn ? 'Started' : '开始时间'}>
              <span className="tabular-nums">{formatTimestamp(detail.timestamp)}</span>
            </Descriptions.Item>
          </Descriptions>
        )}

        {stages?.supported && stages.stages.length > 0 && (
          <Flex vertical gap={6}>
            <div className="jk-stage-strip">
              {stages.stages.map((st) => {
                const cls = `jk-stage-pill jk-stage-pill--${(st.status || '').toLowerCase()}`;
                return (
                  <button
                    key={st.id || st.name}
                    type="button"
                    className={cls}
                    onClick={() => void handleOpenStageLog(st)}
                    style={{ borderStyle: 'solid' }}
                  >
                    <div style={{ fontSize: 12, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {st.name}
                    </div>
                    <div className="tabular-nums" style={{ fontSize: 11.5, marginTop: 2, opacity: 0.9 }}>
                      {formatStageDuration(st.durationMillis)}
                    </div>
                  </button>
                );
              })}
            </div>
            {detail?.building && (
              <div className="jk-stage-progress-track">
                <div className="jk-stage-progress-fill" style={{ width: `${buildProgressPct}%` }} />
              </div>
            )}
          </Flex>
        )}

        {error && <Typography.Text type="danger" style={{ fontSize: 12 }}>{error}</Typography.Text>}

        <Tabs
          defaultActiveKey="console"
          items={[
            {
              key: 'console',
              label: isEn ? 'Console Output' : '控制台日志',
              children: (
                <Flex vertical gap={8}>
                  <Flex align="center" justify="space-between" gap={8}>
                    <Input
                      allowClear
                      prefix={<SearchOutlined />}
                      placeholder={isEn ? 'Filter log lines...' : '按关键字过滤当前日志行...'}
                      value={logFilter}
                      onChange={(e) => setLogFilter(e.target.value)}
                      style={{ maxWidth: 320 }}
                    />
                    <Typography.Text type="secondary" className="tabular-nums" style={{ fontSize: 11 }}>
                      {isEn ? `Offset: ${nextStart} bytes` : `当前偏移：${nextStart} 字节`}
                    </Typography.Text>
                  </Flex>
                  <pre ref={terminalRef} className="jk-log-terminal">
                    {displayedLog || (loading ? (isEn ? 'Loading log...' : '正在拉取控制台日志...') : (isEn ? '(No console output)' : '（暂无控制台输出）'))}
                  </pre>
                </Flex>
              ),
            },
            {
              key: 'meta',
              label: isEn ? `Params & Changes (${(detail?.parameters.length || 0) + (detail?.changeSet.length || 0)})` : `参数与变更（${(detail?.parameters.length || 0) + (detail?.changeSet.length || 0)}）`,
              children: (
                <Flex vertical gap={16}>
                  <div>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                      {isEn ? 'Causes' : '触发原因'}
                    </Typography.Text>
                    {detail?.causes?.length ? detail.causes.map((c, i) => (
                      <Tag key={i} style={{ marginBottom: 4 }}>{c.shortDescription}</Tag>
                    )) : <Typography.Text type="secondary">-</Typography.Text>}
                  </div>
                  <div>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                      {isEn ? 'Parameters' : '构建参数'}
                    </Typography.Text>
                    {detail?.parameters?.length ? (
                      <Descriptions size="small" bordered column={1}>
                        {detail.parameters.map((p) => (
                          <Descriptions.Item key={p.name} label={<span className="mono-text">{p.name}</span>}>
                            <span className="mono-text">{p.masked ? '••••••' : p.value}</span>
                          </Descriptions.Item>
                        ))}
                      </Descriptions>
                    ) : <Typography.Text type="secondary">-</Typography.Text>}
                  </div>
                  <div>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 6 }}>
                      {isEn ? 'SCM Commits' : '代码变更集'}
                    </Typography.Text>
                    {detail?.changeSet?.length ? (
                      <Flex vertical gap={6}>
                        {detail.changeSet.map((cs, idx) => (
                          <div key={cs.commitId || idx} style={{ padding: '6px 10px', borderRadius: 6, border: '1px solid var(--jk-border-subtle)', background: 'var(--jk-bg-subcard)' }}>
                            <Typography.Text className="mono-text" style={{ fontSize: 11, marginRight: 8 }}>
                              {(cs.commitId || '').slice(0, 8)}
                            </Typography.Text>
                            <Typography.Text type="secondary" style={{ fontSize: 12, marginRight: 8 }}>{cs.author}</Typography.Text>
                            <Typography.Text style={{ fontSize: 12 }}>{cs.msg}</Typography.Text>
                          </div>
                        ))}
                      </Flex>
                    ) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No changes' : '无变更记录'} />}
                  </div>
                </Flex>
              ),
            },
            {
              key: 'artifacts',
              label: isEn ? `Artifacts (${detail?.artifacts.length || 0})` : `构建产物（${detail?.artifacts.length || 0}）`,
              children: detail?.artifacts?.length ? (
                <Flex vertical gap={6}>
                  {detail.artifacts.map((a) => (
                    <Flex
                      key={a.relativePath}
                      justify="space-between"
                      align="center"
                      style={{ padding: '8px 12px', borderRadius: 8, border: '1px solid var(--jk-border-subtle)' }}
                    >
                      <div>
                        <Typography.Text strong className="mono-text" style={{ fontSize: 12 }}>{a.fileName}</Typography.Text>
                        <Typography.Text type="secondary" style={{ display: 'block', fontSize: 11 }}>{a.relativePath}</Typography.Text>
                      </div>
                      <Button size="small" icon={<LinkOutlined />} onClick={() => void handleOpenArtifact(a.downloadUrl)}>
                        {isEn ? 'Open / Copy' : '打开 / 复制'}
                      </Button>
                    </Flex>
                  ))}
                </Flex>
              ) : (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No archived artifacts' : '暂无归档产物'} />
              ),
            },
          ]}
        />
      </Flex>

      <Modal
        open={Boolean(stageLogModal)}
        onCancel={() => setStageLogModal(null)}
        width={760}
        title={
          <Space size={8} wrap>
            <span className="mono-text">{`${fullName || '-'} #${number ?? ''}`}</span>
            <Tag>{stageLogModal?.stage.name}</Tag>
            {stageLogModal?.stage.status && <Tag>{stageLogModal.stage.status}</Tag>}
          </Space>
        }
        footer={
          <Space>
            <Button
              icon={<CopyOutlined />}
              disabled={!stageLogModal?.log?.text}
              onClick={() => void copyText(stageLogModal?.log?.text || '').then((ok) => {
                if (ok) message.success(isEn ? 'Stage log copied' : '阶段日志已复制');
              })}
            >
              {isEn ? 'Copy' : '复制'}
            </Button>
            <Button type="primary" onClick={() => setStageLogModal(null)}>
              {isEn ? 'Close' : '关闭'}
            </Button>
          </Space>
        }
      >
        {stageLogModal?.loading ? (
          <div style={{ textAlign: 'center', padding: 36 }}><Spin /></div>
        ) : stageLogModal?.error ? (
          <Typography.Text type="danger">{stageLogModal.error}</Typography.Text>
        ) : stageLogModal?.log?.text ? (
          /<[a-z][\s\S]*>/i.test(stageLogModal.log.text) ? (
            <div className="jk-log-terminal" style={{ maxHeight: 460 }}>
              <SafeHtml html={stageLogModal.log.text} />
            </div>
          ) : (
            <pre className="jk-log-terminal" style={{ maxHeight: 460, margin: 0 }}>
              {stageLogModal.log.text}
            </pre>
          )
        ) : (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No log output for this stage' : '该阶段暂无日志输出'} />
        )}
      </Modal>
    </Drawer>
  );
};
