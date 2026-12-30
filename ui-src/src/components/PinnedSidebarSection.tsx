import React, { useMemo, useState } from 'react';
import { Badge, Tooltip } from 'antd';
import {
  AppstoreOutlined,
  CloseOutlined,
  DownOutlined,
  PlayCircleOutlined,
  PushpinFilled,
  RightOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useWorkbench } from '../context/WorkbenchContext';

interface PinnedSidebarSectionProps {
  collapsed: boolean;
  onExpandSidebar?: () => void;
}

export const PinnedSidebarSection: React.FC<PinnedSidebarSectionProps> = ({
  collapsed,
  onExpandSidebar,
}) => {
  const {
    locale,
    pinnedItems,
    unpinItem,
    setPendingJobFilter,
    openJobDetail,
    openTriggerBuild,
  } = useWorkbench();
  const isEn = locale === 'en';
  const navigate = useNavigate();

  const [open, setOpen] = useState<boolean>(() => {
    try {
      const saved = window.localStorage.getItem('jk:pinnedPanelOpen');
      return saved === null ? true : saved === 'true';
    } catch {
      return true;
    }
  });

  const toggleOpen = () => {
    setOpen((prev) => {
      const next = !prev;
      try {
        window.localStorage.setItem('jk:pinnedPanelOpen', String(next));
      } catch {
        // ignore storage errors
      }
      return next;
    });
  };

  const { pinnedViews, pinnedJobs } = useMemo(() => {
    return {
      pinnedViews: pinnedItems.filter((it) => it.kind === 'view'),
      pinnedJobs: pinnedItems.filter((it) => it.kind === 'job'),
    };
  }, [pinnedItems]);

  if (pinnedItems.length === 0) return null;

  if (collapsed) {
    return (
      <div style={{ padding: '6px 0', display: 'flex', justifyContent: 'center' }}>
        <Tooltip
          placement="right"
          title={isEn ? `Pinned (${pinnedItems.length})` : `已置顶（${pinnedItems.length}）`}
        >
          <button
            type="button"
            className="jk-exec-collapsed-btn"
            onClick={() => {
              setOpen(true);
              onExpandSidebar?.();
            }}
            aria-label={isEn ? 'Expand Pinned items' : '展开已置顶项'}
          >
            <Badge count={pinnedItems.length} size="small" color="#f59e0b" offset={[2, -2]}>
              <PushpinFilled style={{ fontSize: 14, color: 'var(--jk-text-secondary)' }} />
            </Badge>
          </button>
        </Tooltip>
      </div>
    );
  }

  return (
    <section className="jk-pin-section" aria-label={isEn ? 'Pinned items' : '已置顶'}>
      <button
        type="button"
        className="jk-exec-panel-header"
        onClick={toggleOpen}
        aria-expanded={open}
      >
        <span className="jk-exec-panel-title">
          <span>{isEn ? 'PINNED' : '已置顶'}</span>
          <span className="jk-pin-count-pill tabular-nums">{pinnedItems.length}</span>
        </span>
        {open ? (
          <DownOutlined style={{ fontSize: 9, color: 'var(--jk-text-tertiary)' }} />
        ) : (
          <RightOutlined style={{ fontSize: 9, color: 'var(--jk-text-tertiary)' }} />
        )}
      </button>

      {open && (
        <div className="jk-pin-body">
          {pinnedViews.map((item) => (
            <div key={`view:${item.key}`} className="jk-pin-row">
              <button
                type="button"
                className="jk-pin-link"
                title={item.label}
                onClick={() => {
                  setPendingJobFilter({ view: item.key, folderPath: '' });
                  navigate('/jobs');
                }}
              >
                <AppstoreOutlined className="jk-pin-icon jk-pin-icon--view" />
                <span className="jk-pin-label">{item.label}</span>
              </button>
              <span className="jk-pin-actions">
                <Tooltip title={isEn ? 'Unpin' : '取消置顶'}>
                  <button
                    type="button"
                    className="jk-pin-micro-btn jk-pin-micro-btn--danger"
                    aria-label={isEn ? `Unpin ${item.label}` : `取消置顶 ${item.label}`}
                    onClick={() => unpinItem('view', item.key)}
                  >
                    <CloseOutlined />
                  </button>
                </Tooltip>
              </span>
            </div>
          ))}

          {pinnedJobs.map((item) => (
            <div key={`job:${item.key}`} className="jk-pin-row">
              <button
                type="button"
                className="jk-pin-link"
                title={item.key}
                onClick={() => openJobDetail(item.key)}
              >
                <PushpinFilled className="jk-pin-icon jk-pin-icon--job" />
                <span className="jk-pin-label mono-text">{item.label}</span>
              </button>
              <span className="jk-pin-actions">
                <Tooltip title={isEn ? 'Trigger Build' : '触发构建'}>
                  <button
                    type="button"
                    className="jk-pin-micro-btn jk-pin-micro-btn--run"
                    aria-label={isEn ? `Build ${item.label}` : `构建 ${item.label}`}
                    onClick={() => openTriggerBuild(item.key)}
                  >
                    <PlayCircleOutlined />
                  </button>
                </Tooltip>
                <Tooltip title={isEn ? 'Unpin' : '取消置顶'}>
                  <button
                    type="button"
                    className="jk-pin-micro-btn jk-pin-micro-btn--danger"
                    aria-label={isEn ? `Unpin ${item.label}` : `取消置顶 ${item.label}`}
                    onClick={() => unpinItem('job', item.key)}
                  >
                    <CloseOutlined />
                  </button>
                </Tooltip>
              </span>
            </div>
          ))}
        </div>
      )}
    </section>
  );
};
