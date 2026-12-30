import React, { useState } from 'react';
import { Empty, Flex, Progress, Typography } from 'antd';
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

  const r = 56;
  const c = 2 * Math.PI * r;
  let offset = 0;

  const active = segments.find((s) => s.key === hoverKey);

  return (
    <Flex align="center" justify="space-around" wrap gap={16} style={{ padding: '8px 0' }}>
      <svg viewBox="0 0 148 148" width="148" height="148" role="img" aria-label={isEn ? 'Job Status' : '任务状态分布'}>
        <circle cx="74" cy="74" r={r} fill="none" stroke="var(--jk-border-subtle)" strokeWidth="18" />
        <g transform="rotate(-90 74 74)">
          {segments.map((seg) => {
            const len = (seg.value / total) * c;
            const dashOffset = -offset;
            offset += len;
            const dimmed = hoverKey !== null && hoverKey !== seg.key;
            return (
              <circle
                key={seg.key}
                cx="74"
                cy="74"
                r={r}
                fill="none"
                stroke={seg.color}
                strokeWidth={hoverKey === seg.key ? 21 : 18}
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
        <text x="74" y="69" textAnchor="middle" fontSize="24" fontWeight="600" fill="var(--jk-text-primary)">
          {active ? active.value : total}
        </text>
        <text x="74" y="88" textAnchor="middle" fontSize="11" fill="var(--jk-text-tertiary)">
          {active ? active.label : (isEn ? 'Total Jobs' : '任务总数')}
        </text>
      </svg>

      <Flex vertical gap={6} style={{ minWidth: 150, flex: '0 1 200px' }}>
        {segments.map((seg) => (
          <Flex
            key={seg.key}
            align="center"
            justify="space-between"
            gap={10}
            style={{
              cursor: onSelectStatus ? 'pointer' : 'default',
              padding: '2px 6px',
              borderRadius: 6,
              background: hoverKey === seg.key ? 'var(--jk-bg-muted)' : 'transparent',
            }}
            onMouseEnter={() => setHoverKey(seg.key)}
            onMouseLeave={() => setHoverKey(null)}
            onClick={() => onSelectStatus?.(seg.key)}
          >
            <Flex align="center" gap={6}>
              <span style={{ width: 8, height: 8, borderRadius: 2, background: seg.color, display: 'inline-block' }} />
              <Typography.Text style={{ fontSize: 12 }}>{seg.label}</Typography.Text>
            </Flex>
            <Typography.Text className="tabular-nums" type="secondary" style={{ fontSize: 12 }}>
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
}

export const NodeUtilizationChart: React.FC<NodeUtilProps> = ({ nodes, locale }) => {
  const isEn = locale === 'en';
  if (!nodes.length) {
    return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={isEn ? 'No nodes' : '暂无节点数据'} />;
  }
  const top = nodes.slice(0, 6);
  return (
    <Flex vertical gap={10} style={{ padding: '4px 0' }}>
      {top.map((n) => {
        const pct = n.numExecutors > 0 ? Math.round((n.busyExecutors / n.numExecutors) * 100) : 0;
        const strokeColor = n.offline ? '#94a3b8' : pct >= 85 ? '#ef4444' : pct >= 60 ? '#f59e0b' : '#2563eb';
        return (
          <Flex key={n.displayName} vertical gap={3}>
            <Flex justify="space-between" align="center">
              <Typography.Text ellipsis style={{ fontSize: 12, maxWidth: '62%' }}>
                {n.displayName}
              </Typography.Text>
              <Typography.Text className="tabular-nums" type="secondary" style={{ fontSize: 12 }}>
                {n.offline
                  ? (isEn ? 'Offline' : '离线')
                  : `${n.busyExecutors}/${n.numExecutors} (${pct}%)`}
              </Typography.Text>
            </Flex>
            <Progress
              percent={n.offline ? 0 : pct}
              size="small"
              showInfo={false}
              strokeColor={strokeColor}
              trailColor="var(--jk-bg-muted)"
            />
          </Flex>
        );
      })}
    </Flex>
  );
};
