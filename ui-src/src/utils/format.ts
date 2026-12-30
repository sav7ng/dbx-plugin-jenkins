import dayjs from 'dayjs';

export function formatDuration(ms?: number, isEn = false): string {
  if (!ms || ms <= 0) return '-';
  if (ms < 1000) return `${ms}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return isEn ? `${secs}s` : `${secs} 秒`;
  const mins = Math.floor(secs / 60);
  const remSecs = secs % 60;
  if (mins < 60) return isEn ? `${mins}m ${remSecs}s` : `${mins} 分 ${remSecs} 秒`;
  const hrs = Math.floor(mins / 60);
  const remMins = mins % 60;
  return isEn ? `${hrs}h ${remMins}m` : `${hrs} 小时 ${remMins} 分`;
}

export function formatTimestamp(ts?: number): string {
  if (!ts || ts <= 0) return '-';
  const d = dayjs(ts);
  return d.isValid() ? d.format('YYYY-MM-DD HH:mm:ss') : '-';
}

export function formatTimeAgo(ts?: number, isEn = false): string {
  if (!ts || ts <= 0) return '-';
  const diff = Math.max(0, Date.now() - ts);
  const secs = Math.floor(diff / 1000);
  if (secs < 60) return isEn ? `${secs}s ago` : `${secs} 秒前`;
  const mins = Math.floor(secs / 60);
  if (mins < 60) return isEn ? `${mins}m ago` : `${mins} 分钟前`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return isEn ? `${hrs}h ago` : `${hrs} 小时前`;
  const days = Math.floor(hrs / 24);
  return isEn ? `${days}d ago` : `${days} 天前`;
}

export function formatStageDuration(ms?: number): string {
  if (!ms || ms <= 0) return '0ms';
  if (ms < 1000) return `${Math.round(ms)}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remSecs = secs % 60;
  return `${mins}min ${remSecs}s`;
}

export function formatStageDateParts(ts?: number, isEn = false): { dateLabel: string; timeLabel: string } {
  if (!ts || ts <= 0) return { dateLabel: '-', timeLabel: '' };
  const d = dayjs(ts);
  if (!d.isValid()) return { dateLabel: '-', timeLabel: '' };
  return {
    dateLabel: isEn ? d.format('MMM D') : d.format('M月D日'),
    timeLabel: d.format('HH:mm'),
  };
}
