import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { Badge, Popconfirm, Tooltip, message } from 'antd';
import {
  CloseOutlined,
  DesktopOutlined,
  DownOutlined,
  RightOutlined,
  SendOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { invokeRPC } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';
import type { ExecutorSlot, NodeInfo } from '../types/jenkins';

interface BuildExecutorPanelProps {
  collapsed: boolean;
  onExpandSidebar?: () => void;
}

function getBuildLabel(slot: ExecutorSlot): { jobLabel: string; numLabel: string } {
  if (slot.buildFullName) {
    const short = slot.buildFullName.split('/').filter(Boolean).pop() || slot.buildFullName;
    return {
      jobLabel: short,
      numLabel: slot.buildNumber && slot.buildNumber > 0 ? `#${slot.buildNumber}` : '',
    };
  }
  const disp = (slot.buildDisplay || '').trim();
  const match = disp.match(/^(.*?)\s+(#\d+)$/);
  if (match) {
    return { jobLabel: match[1], numLabel: match[2] };
  }
  return {
    jobLabel: disp || 'running',
    numLabel: slot.buildNumber && slot.buildNumber > 0 ? `#${slot.buildNumber}` : '',
  };
}

export const BuildExecutorPanel: React.FC<BuildExecutorPanelProps> = ({
  collapsed,
  onExpandSidebar,
}) => {
  const { connectionId, locale, refreshTick, openBuildConsole } = useWorkbench();
  const isEn = locale === 'en';
  const navigate = useNavigate();

  const [nodes, setNodes] = useState<NodeInfo[]>([]);
  const [panelOpen, setPanelOpen] = useState<boolean>(() => {
    try {
      const saved = window.localStorage.getItem('jk:execPanelOpen');
      return saved === null ? true : saved === 'true';
    } catch {
      return true;
    }
  });

  const toggleOpen = () => {
    setPanelOpen((prev) => {
      const next = !prev;
      try {
        window.localStorage.setItem('jk:execPanelOpen', String(next));
      } catch {
        // ignore storage errors
      }
      return next;
    });
  };

  const loadNodes = useCallback(async () => {
    if (!connectionId) return;
    try {
      const res = await invokeRPC<{ items: NodeInfo[] }>('jenkins/nodes/list', { connectionId });
      setNodes(res.items || []);
    } catch {
      // Keep last snapshot silently on transient polling errors.
    }
  }, [connectionId]);

  useEffect(() => {
    if (!connectionId) return;
    void loadNodes();
    const timer = window.setInterval(() => void loadNodes(), 5000);
    return () => window.clearInterval(timer);
  }, [connectionId, refreshTick, loadNodes]);

  const activeBuildCount = useMemo(() => {
    let count = 0;
    for (const n of nodes) {
      count += (n.oneOffExecutors || []).filter((e) => !e.idle && (e.buildFullName || e.buildDisplay)).length;
      count += (n.executors || []).filter((e) => !e.idle && (e.buildFullName || e.buildDisplay)).length;
    }
    return count;
  }, [nodes]);

  const handleStop = async (slot: ExecutorSlot) => {
    if (!connectionId || !slot.buildFullName || !slot.buildNumber) return;
    try {
      await invokeRPC('jenkins/builds/stop', {
        connectionId,
        fullName: slot.buildFullName,
        number: slot.buildNumber,
        mode: 'stop',
      });
      message.success(isEn ? 'Stop signal sent' : '已发送停止指令');
      void loadNodes();
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    }
  };

  if (collapsed) {
    return (
      <div style={{ padding: '10px 0', display: 'flex', justifyContent: 'center' }}>
        <Tooltip
          placement="right"
          title={
            isEn
              ? `Build Executor Status (${activeBuildCount} active)`
              : `构建执行状态（${activeBuildCount} 个运行中）`
          }
        >
          <button
            type="button"
            className="jk-exec-collapsed-btn"
            onClick={() => {
              setPanelOpen(true);
              onExpandSidebar?.();
            }}
            aria-label={isEn ? 'Expand Build Executor Status' : '展开构建执行状态'}
          >
            <Badge count={activeBuildCount} size="small" color="#2563eb" offset={[2, -2]}>
              <DesktopOutlined style={{ fontSize: 15, color: 'var(--jk-text-secondary)' }} />
            </Badge>
          </button>
        </Tooltip>
      </div>
    );
  }

  return (
    <section className="jk-exec-panel" aria-label={isEn ? 'Build Executor Status' : '构建执行状态'}>
      <button
        type="button"
        className="jk-exec-panel-header"
        onClick={toggleOpen}
        aria-expanded={panelOpen}
      >
        <span className="jk-exec-panel-title">
          <span>{isEn ? 'BUILD EXECUTORS' : '构建执行状态'}</span>
          {activeBuildCount > 0 && (
            <span className="jk-exec-count-pill tabular-nums">{activeBuildCount}</span>
          )}
        </span>
        {panelOpen ? (
          <DownOutlined style={{ fontSize: 9, color: 'var(--jk-text-tertiary)' }} />
        ) : (
          <RightOutlined style={{ fontSize: 9, color: 'var(--jk-text-tertiary)' }} />
        )}
      </button>

      {panelOpen && (
        <div className="jk-exec-panel-body">
          {nodes.length === 0 ? (
            <div className="jk-exec-empty">
              {isEn ? 'No nodes' : '暂无节点信息'}
            </div>
          ) : (
            nodes.map((node) => {
              const activeOneOffs = (node.oneOffExecutors || []).filter(
                (e) => !e.idle && (e.buildFullName || e.buildDisplay),
              );
              const activeExecs = (node.executors || []).filter(
                (e) => !e.idle && (e.buildFullName || e.buildDisplay),
              );
              const isBusy = activeOneOffs.length > 0 || activeExecs.length > 0 || node.busyExecutors > 0;
              const dotCls = node.offline
                ? 'jk-exec-dot--offline'
                : isBusy
                  ? 'jk-exec-dot--busy'
                  : 'jk-exec-dot--idle';

              return (
                <div key={node.displayName} className="jk-exec-node-group">
                  <button
                    type="button"
                    className="jk-exec-node-row"
                    title={node.offline ? (node.offlineCauseReason || (isEn ? 'Offline' : '离线')) : node.displayName}
                    onClick={() => navigate('/nodes')}
                  >
                    <span className={`jk-exec-dot ${dotCls}`} aria-hidden="true" />
                    <span className={`jk-exec-node-name ${node.offline ? 'jk-exec-node-name--offline' : ''}`}>
                      {node.displayName}
                    </span>
                    <span className="jk-exec-node-status tabular-nums">
                      {node.offline ? (
                        <span className="jk-exec-offline-text">{isEn ? 'offline' : '离线'}</span>
                      ) : (
                        `${node.busyExecutors}/${node.numExecutors}`
                      )}
                    </span>
                  </button>

                  {activeOneOffs.map((slot, idx) => {
                    const { jobLabel, numLabel } = getBuildLabel(slot);
                    const pct = slot.progress >= 0 ? Math.max(6, Math.min(100, slot.progress)) : 0;
                    const canOpen = Boolean(slot.buildFullName && slot.buildNumber);
                    return (
                      <div key={`oo-${idx}-${slot.buildNumber}`} className="jk-exec-build-card">
                        <div className="jk-exec-build-line">
                          <SendOutlined className="jk-exec-build-icon" />
                          <button
                            type="button"
                            className="jk-exec-build-link"
                            title={slot.buildFullName || slot.buildDisplay}
                            disabled={!canOpen}
                            onClick={() => canOpen && openBuildConsole(slot.buildFullName!, slot.buildNumber!)}
                          >
                            <span className="jk-exec-build-name">{jobLabel}</span>
                            {numLabel && <span className="jk-exec-build-num tabular-nums">{numLabel}</span>}
                          </button>
                          {canOpen && (
                            <Popconfirm
                              placement="right"
                              title={isEn ? 'Stop this build?' : '确认停止该构建？'}
                              onConfirm={() => void handleStop(slot)}
                            >
                              <button
                                type="button"
                                className="jk-exec-stop-btn"
                                aria-label={isEn ? 'Stop build' : '停止构建'}
                              >
                                <CloseOutlined />
                              </button>
                            </Popconfirm>
                          )}
                        </div>
                        <div className="jk-exec-progress-track">
                          <div
                            className={`jk-exec-progress-bar ${pct === 0 ? 'jk-exec-progress-bar--indeterminate' : ''}`}
                            style={pct > 0 ? { width: `${pct}%` } : undefined}
                          />
                        </div>
                      </div>
                    );
                  })}

                  {activeExecs.map((slot, idx) => {
                    const { jobLabel, numLabel } = getBuildLabel(slot);
                    const pct = slot.progress >= 0 ? Math.max(6, Math.min(100, slot.progress)) : 0;
                    const canOpen = Boolean(slot.buildFullName && slot.buildNumber);
                    return (
                      <div key={`ex-${slot.number}-${idx}`} className="jk-exec-build-card jk-exec-build-card--part">
                        <div className="jk-exec-build-line">
                          <button
                            type="button"
                            className="jk-exec-build-link"
                            title={slot.buildFullName || slot.buildDisplay}
                            disabled={!canOpen}
                            onClick={() => canOpen && openBuildConsole(slot.buildFullName!, slot.buildNumber!)}
                          >
                            <span className="jk-exec-build-name">{jobLabel}</span>
                            {numLabel && <span className="jk-exec-build-num tabular-nums">{numLabel}</span>}
                          </button>
                          {slot.isPart && <span className="jk-exec-part">(part)</span>}
                          {canOpen && (
                            <Popconfirm
                              placement="right"
                              title={isEn ? 'Stop this build?' : '确认停止该构建？'}
                              onConfirm={() => void handleStop(slot)}
                            >
                              <button
                                type="button"
                                className="jk-exec-stop-btn"
                                aria-label={isEn ? 'Stop build' : '停止构建'}
                              >
                                <CloseOutlined />
                              </button>
                            </Popconfirm>
                          )}
                        </div>
                        <div className="jk-exec-progress-track">
                          <div
                            className={`jk-exec-progress-bar ${pct === 0 ? 'jk-exec-progress-bar--indeterminate' : ''}`}
                            style={pct > 0 ? { width: `${pct}%` } : undefined}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              );
            })
          )}
        </div>
      )}
    </section>
  );
};
