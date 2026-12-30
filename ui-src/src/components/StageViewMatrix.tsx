import React, { useCallback, useEffect, useState } from 'react';
import { Button, Empty, Flex, Modal, Space, Spin, Tag, Tooltip, Typography, message } from 'antd';
import { CodeOutlined, CopyOutlined, ReloadOutlined, SyncOutlined } from '@ant-design/icons';
import { copyText, invokeRPC } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';
import type { JobStageView, PipelineStage, StageLogResult } from '../types/jenkins';
import { formatStageDateParts, formatStageDuration } from '../utils/format';
import { SafeHtml } from './SafeHtml';

interface StageViewMatrixProps {
  fullName: string;
  limit?: number;
  compact?: boolean;
  refreshKey?: number;
}

interface StageLogModalState {
  buildNumber: number;
  stage: PipelineStage;
  loading: boolean;
  log?: StageLogResult;
  error?: string;
}

function stageToneClass(status?: string): string {
  const s = (status || '').toUpperCase();
  if (s === 'SUCCESS') return 'jk-stage-cell--success';
  if (s === 'IN_PROGRESS') return 'jk-stage-cell--in_progress';
  if (s === 'FAILED' || s === 'FAILURE') return 'jk-stage-cell--failed';
  if (s === 'UNSTABLE') return 'jk-stage-cell--unstable';
  if (s === 'PAUSED_PENDING_INPUT') return 'jk-stage-cell--paused';
  return 'jk-stage-cell--empty';
}

function buildPillToneClass(status?: string): string {
  const s = (status || '').toUpperCase();
  if (s === 'SUCCESS') return 'jk-build-pill--success';
  if (s === 'IN_PROGRESS' || s === 'BUILDING') return 'jk-build-pill--in_progress';
  if (s === 'FAILED' || s === 'FAILURE') return 'jk-build-pill--failed';
  if (s === 'UNSTABLE') return 'jk-build-pill--unstable';
  return 'jk-build-pill--aborted';
}

function calcProgressPct(durationMs: number, estimatedMs?: number, avgMs?: number): number {
  const denom = (estimatedMs && estimatedMs > 0 ? estimatedMs : avgMs) || 0;
  if (denom <= 0) return 45;
  const pct = Math.round((durationMs / denom) * 100);
  return Math.max(12, Math.min(94, pct));
}

export const StageViewMatrix: React.FC<StageViewMatrixProps> = ({
  fullName,
  limit = 10,
  compact = false,
  refreshKey = 0,
}) => {
  const { connectionId, locale, openBuildConsole } = useWorkbench();
  const isEn = locale === 'en';
  const [data, setData] = useState<JobStageView | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [logModal, setLogModal] = useState<StageLogModalState | null>(null);

  const load = useCallback(async (silent = false) => {
    if (!connectionId || !fullName) return;
    if (!silent) setLoading(true);
    try {
      const res = await invokeRPC<JobStageView>('jenkins/jobs/stageView', {
        connectionId,
        fullName,
        limit,
      });
      setData(res);
      setError('');
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      if (!silent) setLoading(false);
    }
  }, [connectionId, fullName, limit]);

  useEffect(() => {
    void load(false);
  }, [load, refreshKey]);

  const hasRunning = Boolean(data?.runs?.some((r) => (r.status || '').toUpperCase() === 'IN_PROGRESS'));

  useEffect(() => {
    if (!hasRunning) return;
    const timer = window.setInterval(() => {
      void load(true);
    }, 4000);
    return () => window.clearInterval(timer);
  }, [hasRunning, load]);

  const handleOpenStageLog = async (buildNumber: number, stage: PipelineStage) => {
    if (!stage.id) {
      openBuildConsole(fullName, buildNumber);
      return;
    }
    setLogModal({ buildNumber, stage, loading: true });
    try {
      const res = await invokeRPC<StageLogResult>('jenkins/builds/stageLog', {
        connectionId,
        fullName,
        number: buildNumber,
        stageId: stage.id,
      });
      if (!res.supported) {
        setLogModal(null);
        openBuildConsole(fullName, buildNumber);
        return;
      }
      setLogModal({ buildNumber, stage, loading: false, log: res });
    } catch (err) {
      setLogModal({
        buildNumber,
        stage,
        loading: false,
        error: err instanceof Error ? err.message : String(err),
      });
    }
  };

  const handleCopyStageLog = async () => {
    const text = logModal?.log?.text || '';
    if (!text) return;
    const ok = await copyText(text);
    if (ok) message.success(isEn ? 'Stage log copied' : '阶段日志已复制');
    else message.warning(isEn ? 'Copy failed' : '复制失败');
  };

  if (loading && !data) {
    return (
      <div style={{ textAlign: 'center', padding: compact ? 20 : 36 }}>
        <Spin size={compact ? 'small' : 'default'} />
      </div>
    );
  }

  if (error && !data) {
    return <Typography.Text type="danger" style={{ fontSize: 12 }}>{error}</Typography.Text>;
  }

  if (!data || !data.supported) {
    return (
      <div style={{ padding: compact ? '12px 16px' : '16px', borderRadius: 10, border: '1px solid var(--jk-border-subtle)', background: 'var(--jk-bg-subcard)' }}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={
            isEn
              ? 'Stage View is unavailable for this job (requires Pipeline Stage View / wfapi).'
              : '该任务暂无 Stage View 数据（需 Pipeline 任务及 Stage View 插件支持）。'
          }
        />
      </div>
    );
  }

  const maxAvgStage = Math.max(1, ...data.stageNames.map((n) => data.averageStageTimes[n] || 0));

  return (
    <div className="jk-stage-matrix-wrap">
      <div className="jk-stage-matrix-header">
        <Space size={8}>
          <Typography.Text strong style={{ fontSize: compact ? 13 : 14 }}>
            Stage View
          </Typography.Text>
          <Tag className="tabular-nums">{isEn ? `${data.runs.length} runs` : `${data.runs.length} 次构建`}</Tag>
          {hasRunning && (
            <Tag color="processing" icon={<SyncOutlined spin />}>
              {isEn ? 'Live 4s' : '实时刷新 4s'}
            </Tag>
          )}
        </Space>
        <Button size="small" icon={<ReloadOutlined spin={loading} />} onClick={() => void load(false)}>
          {isEn ? 'Refresh' : '刷新'}
        </Button>
      </div>

      {data.runs.length === 0 || data.stageNames.length === 0 ? (
        <div style={{ padding: 20 }}>
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No pipeline runs yet' : '暂无流水线构建记录'} />
        </div>
      ) : (
        <div className="jk-stage-matrix-scroll">
          <table className="jk-stage-table">
            <thead>
              <tr>
                <th className="jk-stage-sticky-col" style={{ background: 'var(--jk-bg-subcard)', borderBottom: '1px solid var(--jk-border-subtle)' }} />
                {data.stageNames.map((name) => (
                  <th key={name} className="jk-stage-head-cell">
                    {name}
                  </th>
                ))}
              </tr>
              <tr className="jk-stage-avg-row">
                <td className="jk-stage-sticky-col jk-stage-avg-label">
                  <div>{isEn ? 'Average stage times:' : '平均阶段耗时：'}</div>
                  <div style={{ fontSize: 11, color: 'var(--jk-text-tertiary)' }}>
                    {isEn
                      ? `(full run time: ~${formatStageDuration(data.averageFullRunTimeMs)})`
                      : `（完整耗时：约 ${formatStageDuration(data.averageFullRunTimeMs)}）`}
                  </div>
                </td>
                {data.stageNames.map((name) => {
                  const avg = data.averageStageTimes[name] || 0;
                  const barPct = avg > 0 ? Math.max(8, Math.round((avg / maxAvgStage) * 100)) : 4;
                  return (
                    <td key={name} className="jk-stage-avg-cell">
                      <div>{formatStageDuration(avg)}</div>
                      <div className="jk-stage-avg-bar">
                        <div className="jk-stage-avg-bar-fill" style={{ width: `${barPct}%` }} />
                      </div>
                    </td>
                  );
                })}
              </tr>
            </thead>
            <tbody>
              {data.runs.map((run) => {
                const { dateLabel, timeLabel } = formatStageDateParts(run.startTimeMillis, isEn);
                const stageByName = new Map<string, PipelineStage>();
                for (const st of run.stages || []) {
                  stageByName.set(st.name, st);
                }
                const isRunning = (run.status || '').toUpperCase() === 'IN_PROGRESS';
                const commitTooltip = run.commits?.length ? (
                  <div style={{ maxWidth: 320 }}>
                    {run.commits.map((c, idx) => (
                      <div key={c.commitId || idx} style={{ marginBottom: idx < run.commits!.length - 1 ? 4 : 0 }}>
                        <span style={{ opacity: 0.75, marginRight: 6 }}>{(c.commitId || '').slice(0, 7)}</span>
                        <span style={{ fontWeight: 600, marginRight: 6 }}>{c.author}</span>
                        <span>{c.msg}</span>
                      </div>
                    ))}
                  </div>
                ) : null;

                return (
                  <React.Fragment key={run.number}>
                    <tr>
                      <td className="jk-stage-sticky-col">
                        <div className="jk-stage-run-meta">
                          <Tooltip title={isEn ? 'Open full build console' : '打开完整构建日志'}>
                            <button
                              type="button"
                              className={`jk-build-pill tabular-nums ${buildPillToneClass(run.status)}`}
                              onClick={() => openBuildConsole(fullName, run.number)}
                            >
                              {`#${run.number}`}
                            </button>
                          </Tooltip>
                          <div className="jk-stage-date-box">
                            <div className="jk-stage-date-main">{dateLabel}</div>
                            {timeLabel && <div className="jk-stage-date-time">{timeLabel}</div>}
                          </div>
                          {run.commitCount > 0 ? (
                            <Tooltip title={commitTooltip}>
                              <div className="jk-commit-badge jk-commit-badge--has tabular-nums">
                                <div>{run.commitCount}</div>
                                <div>{isEn ? (run.commitCount === 1 ? 'commit' : 'commits') : '次提交'}</div>
                              </div>
                            </Tooltip>
                          ) : (
                            <div className="jk-commit-badge jk-commit-badge--none">
                              {isEn ? (
                                <>
                                  <div>No</div>
                                  <div>Changes</div>
                                </>
                              ) : (
                                <>
                                  <div>无</div>
                                  <div>变更</div>
                                </>
                              )}
                            </div>
                          )}
                        </div>
                      </td>

                      {data.stageNames.map((stageName) => {
                        const st = stageByName.get(stageName);
                        if (!st || (st.status || '').toUpperCase() === 'NOT_EXECUTED') {
                          return (
                            <td key={stageName} className="jk-stage-cell-td">
                              <div className="jk-stage-cell jk-stage-cell--empty" />
                            </td>
                          );
                        }
                        const isLong = st.durationMillis >= 60000;
                        const cellCls = [
                          'jk-stage-cell',
                          stageToneClass(st.status),
                          isLong ? 'jk-stage-cell--long' : '',
                        ]
                          .filter(Boolean)
                          .join(' ');
                        return (
                          <td key={stageName} className="jk-stage-cell-td">
                            <Tooltip title={`${stageName} · ${st.status} · ${formatStageDuration(st.durationMillis)}`}>
                              <button
                                type="button"
                                className={cellCls}
                                onClick={() => void handleOpenStageLog(run.number, st)}
                              >
                                <span>{formatStageDuration(st.durationMillis)}</span>
                              </button>
                            </Tooltip>
                          </td>
                        );
                      })}
                    </tr>

                    {isRunning && (
                      <tr className="jk-stage-progress-row">
                        <td className="jk-stage-sticky-col" style={{ borderBottom: '1px solid var(--jk-border-subtle)' }} />
                        <td colSpan={data.stageNames.length}>
                          <div className="jk-stage-progress-track">
                            <div
                              className="jk-stage-progress-fill"
                              style={{
                                width: `${calcProgressPct(
                                  run.durationMillis,
                                  run.estimatedDurationMillis,
                                  data.averageFullRunTimeMs,
                                )}%`,
                              }}
                            />
                          </div>
                        </td>
                      </tr>
                    )}
                  </React.Fragment>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <Modal
        open={Boolean(logModal)}
        onCancel={() => setLogModal(null)}
        width={780}
        title={
          <Space size={8} wrap>
            <span className="mono-text">{`${fullName} #${logModal?.buildNumber ?? ''}`}</span>
            <Tag>{logModal?.stage.name}</Tag>
            {logModal?.stage.status && <Tag color={logModal.stage.status === 'SUCCESS' ? 'success' : logModal.stage.status === 'FAILED' ? 'error' : 'processing'}>{logModal.stage.status}</Tag>}
          </Space>
        }
        footer={
          <Flex justify="space-between" align="center">
            <Button
              icon={<CodeOutlined />}
              onClick={() => {
                if (logModal) {
                  openBuildConsole(fullName, logModal.buildNumber);
                  setLogModal(null);
                }
              }}
            >
              {isEn ? 'Open Full Console' : '打开完整构建日志'}
            </Button>
            <Space>
              <Button icon={<CopyOutlined />} onClick={() => void handleCopyStageLog()} disabled={!logModal?.log?.text}>
                {isEn ? 'Copy' : '复制'}
              </Button>
              <Button type="primary" onClick={() => setLogModal(null)}>
                {isEn ? 'Close' : '关闭'}
              </Button>
            </Space>
          </Flex>
        }
      >
        {logModal?.loading ? (
          <div style={{ textAlign: 'center', padding: 36 }}><Spin /></div>
        ) : logModal?.error ? (
          <Typography.Text type="danger">{logModal.error}</Typography.Text>
        ) : logModal?.log?.text ? (
          /<[a-z][\s\S]*>/i.test(logModal.log.text) ? (
            <div className="jk-log-terminal" style={{ maxHeight: 460 }}>
              <SafeHtml html={logModal.log.text} />
            </div>
          ) : (
            <pre className="jk-log-terminal" style={{ maxHeight: 460, margin: 0 }}>
              {logModal.log.text}
            </pre>
          )
        ) : (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No log output for this stage' : '该阶段暂无日志输出'} />
        )}
      </Modal>
    </div>
  );
};
