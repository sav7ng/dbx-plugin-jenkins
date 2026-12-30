export type LocaleKey = 'zh-CN' | 'en';

export interface Messages {
  appName: string;
  appSubtitle: string;
  groupOverview: string;
  groupCicd: string;
  groupSystem: string;
  navDashboard: string;
  navJobs: string;
  navBuilds: string;
  navNodes: string;
  navMcp: string;
  refresh: string;
  loading: string;
  empty: string;
}

const zhCN: Messages = {
  appName: 'Jenkins',
  appSubtitle: 'CI/CD 控制台',
  groupOverview: '总览',
  groupCicd: '构建与节点',
  groupSystem: '系统与能力',
  navDashboard: '集群概览',
  navJobs: '任务与流水线',
  navBuilds: '队列与构建',
  navNodes: '节点与执行器',
  navMcp: '连接与 MCP',
  refresh: '刷新',
  loading: '加载中...',
  empty: '暂无数据',
};

const en: Messages = {
  appName: 'Jenkins',
  appSubtitle: 'CI/CD Console',
  groupOverview: 'Overview',
  groupCicd: 'CI/CD & Nodes',
  groupSystem: 'System',
  navDashboard: 'Dashboard',
  navJobs: 'Jobs & Folders',
  navBuilds: 'Queue & Builds',
  navNodes: 'Nodes & Executors',
  navMcp: 'Connection & MCP',
  refresh: 'Refresh',
  loading: 'Loading...',
  empty: 'No data',
};

export function normalizeLocale(raw?: string): LocaleKey {
  const v = (raw || '').toLowerCase();
  return v.startsWith('en') ? 'en' : 'zh-CN';
}

export function getMessages(locale: LocaleKey): Messages {
  return locale === 'en' ? en : zhCN;
}
