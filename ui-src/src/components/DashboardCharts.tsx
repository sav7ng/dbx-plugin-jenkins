import React, { useMemo, useState } from 'react';
import { Empty, Flex, Typography } from 'antd';
import type { LocaleKey } from '../i18n/messages';
import type { JobStatusCounts, NodeInfo } from '../types/jenkins';

interface DonutProps {
  counts: JobStatusCounts;
  locale: LocaleKey;
  onSelectStatus?: (status: string) => void;
}

export const JobStatusDonut: React.FC<DonutProps> = ({ counts, locale, onSelectStatus }) => {
  const isEn = locale === 'en';
  const [hoverKey, setHoverKey] = useState<string | null>(null);

  const segments = [
    { key: 'SUCCESS', label: isEn ? 'Success' : '成功', value: counts.success, color: '#10b981' },
    { key: 'FAILURE', label: isEn ? 'Failure' : '失败', value: counts.failure, color: '#ef4444' },
    { key: 'BUILDING', label: isEn ? 'Running' : '构建中', value: counts.building, color: '#3b82f6' },
    { key: 'UNSTABLE', label: isEn ? 'Unstable' : '不稳定', value: counts.unstable, color: '#f59e0b' },
    { key: 'ABORTED', label: isEn ? 'Aborted' : '已中止', value: counts.aborted, color: '#94a3b8' },
    { key: 'DISABLED', label: isEn ? 'Disabled' : '已禁用', value: counts.disabled, color: '#64748b' },
    { key: 'NOT_BUILT', label: isEn ? 'Not Built' : '未构建', value: counts.notBuilt, color: '#cbd5e1' },
  ].filter((s) => s.value > 0);

  const total = segments.reduce((acc, s) => acc + s.value, 0);
  if (total === 0) {
    return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No jobs found' : '暂无任务数据'} />;
  }

  const r = 44;
  const c = 2 * Math.PI * r;
  let offset = 0;

  const active = segments.find((s) => s.key === hoverKey);

  return (
    <Flex align="center" justify="space-between" gap={16} style={{ width: '100%' }}>
      <svg
        viewBox="0 0 118 118"
        width="118"
        height="118"
        style={{ flexShrink: 0 }}
        role="img"
        aria-label={isEn ? 'Job Status' : '任务状态分布'}
      >
        <circle cx="59" cy="59" r={r} fill="none" stroke="var(--jk-border-subtle)" strokeWidth="14" />
        <g transform="rotate(-90 59 59)">
          {segments.map((seg) => {
            const len = (seg.value / total) * c;
            const dashOffset = -offset;
            offset += len;
            const dimmed = hoverKey !== null && hoverKey !== seg.key;
            return (
              <circle
                key={seg.key}
                cx="59"
                cy="59"
                r={r}
                fill="none"
                stroke={seg.color}
                strokeWidth={hoverKey === seg.key ? 16.5 : 14}
                strokeDasharray={`${Math.max(1, len - 1)} ${c}`}
                strokeDashoffset={dashOffset}
                opacity={dimmed ? 0.35 : 1}
                className="jk-donut-seg"
                onMouseEnter={() => setHoverKey(seg.key)}
                onMouseLeave={() => setHoverKey(null)}
                onClick={() => onSelectStatus?.(seg.key)}
              />
            );
          })}
        </g>
        <text x="59" y="56" textAnchor="middle" fontSize="20" fontWeight="600" fill="var(--jk-text-primary)">
          {active ? active.value : total}
        </text>
        <text x="59" y="72" textAnchor="middle" fontSize="10.5" fill="var(--jk-text-tertiary)">
          {active ? active.label : (isEn ? 'Total Jobs' : '任务总数')}
        </text>
      </svg>

      <Flex vertical gap={4} style={{ flex: 1, minWidth: 0 }}>
        {segments.map((seg) => (
          <Flex
            key={seg.key}
            align="center"
            justify="space-between"
            gap={10}
            style={{
              cursor: onSelectStatus ? 'pointer' : 'default',
              padding: '3px 8px',
              borderRadius: 6,
              background: hoverKey === seg.key ? 'var(--jk-bg-muted)' : 'transparent',
              transition: 'background-color 140ms ease',
            }}
            onMouseEnter={() => setHoverKey(seg.key)}
            onMouseLeave={() => setHoverKey(null)}
            onClick={() => onSelectStatus?.(seg.key)}
          >
            <Flex align="center" gap={6} style={{ minWidth: 0 }}>
              <span style={{ width: 7, height: 7, borderRadius: 2, background: seg.color, display: 'inline-block', flexShrink: 0 }} />
              <Typography.Text style={{ fontSize: 12 }} ellipsis>{seg.label}</Typography.Text>
            </Flex>
            <Typography.Text className="tabular-nums" type="secondary" style={{ fontSize: 12, flexShrink: 0 }}>
              {`${seg.value} (${Math.round((seg.value / total) * 100)}%)`}
            </Typography.Text>
          </Flex>
        ))}
      </Flex>
    </Flex>
  );
};

interface NodeUtilProps {
  nodes: NodeInfo[];
  locale: LocaleKey;
  onSelectNode?: (node: NodeInfo) => void;
}

export const NodeUtilizationChart: React.FC<NodeUtilProps> = ({ nodes, locale, onSelectNode }) => {
  const isEn = locale === 'en';

  const sorted = useMemo(() => {
    return [...nodes]
      .sort((a, b) => {
        if (a.offline !== b.offline) return a.offline ? 1 : -1;
        const pctA = a.numExecutors > 0 ? a.busyExecutors / a.numExecutors : 0;
        const pctB = b.numExecutors > 0 ? b.busyExecutors / b.numExecutors : 0;
        if (pctB !== pctA) return pctB - pctA;
        return a.displayName.localeCompare(b.displayName);
      })
      .slice(0, 8);
  }, [nodes]);

  if (!sorted.length) {
    return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No nodes' : '暂无节点数据'} />;
  }

  return (
    <div className="jk-util-grid">
      {sorted.map((n) => {
        const pct = n.numExecutors > 0 ? Math.round((n.busyExecutors / n.numExecutors) * 100) : 0;
        const fillColor = n.offline
          ? '#71717a'
          : pct >= 85
            ? '#ef4444'
            : pct >= 60
              ? '#f59e0b'
              : pct > 0
                ? '#3b82f6'
                : 'transparent';
        return (
          <button
            key={n.displayName}
            type="button"
            className="jk-util-item"
            onClick={() => onSelectNode?.(n)}
            title={n.offline ? (n.offlineCauseReason || (isEn ? 'Offline' : '离线')) : `${n.displayName}: ${n.busyExecutors}/${n.numExecutors}`}
          >
            <div className="jk-util-row">
              <span className="jk-util-name">{n.displayName}</span>
              <span className={`jk-util-val tabular-nums ${n.offline ? 'jk-util-val--offline' : ''}`}>
                {n.offline ? (isEn ? 'Offline' : '离线') : `${n.busyExecutors}/${n.numExecutors} (${pct}%)`}
              </span>
            </div>
            <div className="jk-util-track">
              <div
                className="jk-util-fill"
                style={{ width: n.offline ? '0%' : `${pct}%`, background: fillColor }}
              />
            </div>
          </button>
        );
      })}
    </div>
  );
};
