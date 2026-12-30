import type { DashboardOverview } from '../types/jenkins';

export const DASHBOARD_CACHE_KEY = 'dashboard:overview:v1';

export interface DashboardCacheEntry {
  overview: DashboardOverview;
  updatedAt: number;
}

const memCache = new Map<string, DashboardCacheEntry>();

export function readDashboardMemCache(connectionId: string): DashboardCacheEntry | null {
  if (!connectionId) return null;
  return memCache.get(connectionId) ?? null;
}

export function writeDashboardMemCache(connectionId: string, entry: DashboardCacheEntry): void {
  if (!connectionId) return;
  memCache.set(connectionId, entry);
}

export function isValidCacheEntry(raw: unknown): raw is DashboardCacheEntry {
  if (!raw || typeof raw !== 'object') return false;
  const c = raw as Partial<DashboardCacheEntry>;
  return Boolean(c.overview && typeof c.overview === 'object' && typeof c.updatedAt === 'number' && c.updatedAt > 0);
}
