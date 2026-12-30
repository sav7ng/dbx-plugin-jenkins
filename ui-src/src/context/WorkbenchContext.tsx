import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { hasExplicitHostTheme, invokeRPC, readHostAppearance, storageGet, storageSet, waitForHost } from '../bridge/dbx';
import { getMessages, normalizeLocale } from '../i18n/messages';
import type { LocaleKey, Messages } from '../i18n/messages';
import type { ConnectionStatus, ViewSummary } from '../types/jenkins';
import {
  isItemPinned,
  normalizePinnedItems,
  PINNED_STORAGE_KEY,
  removePinnedItem,
  togglePinnedItem,
  type PinnedItem,
  type PinnedItemKind,
} from '../utils/pinnedItems';

export type ThemeMode = 'auto' | 'light' | 'dark';

export interface PendingJobFilter {
  folderPath?: string;
  view?: string;
  status?: string;
  keyword?: string;
  recursive?: boolean;
}

export interface PendingConsoleTarget {
  fullName: string;
  number: number;
}

interface WorkbenchContextValue {
  ready: boolean;
  connectionId: string;
  connectionName: string;
  locale: LocaleKey;
  t: Messages;
  isDark: boolean;
  hostAppearance: 'light' | 'dark';
  themeMode: ThemeMode;
  setThemeMode: (mode: ThemeMode) => void;
  themeTokens: Record<string, string>;
  refreshTick: number;
  triggerRefresh: () => void;
  status: ConnectionStatus | null;
  statusError: string;
  views: ViewSummary[];
  reloadMeta: () => Promise<void>;
  reconnect: () => Promise<void>;
  pendingJobFilter: PendingJobFilter | null;
  setPendingJobFilter: (f: PendingJobFilter | null) => void;
  consoleTarget: PendingConsoleTarget | null;
  openBuildConsole: (fullName: string, number: number) => void;
  closeBuildConsole: () => void;
  detailTarget: string | null;
  openJobDetail: (fullName: string) => void;
  closeJobDetail: () => void;
  triggerTarget: string | null;
  openTriggerBuild: (fullName: string) => void;
  closeTriggerBuild: () => void;
  pinnedItems: PinnedItem[];
  isPinned: (kind: PinnedItemKind, key: string) => boolean;
  togglePin: (item: { kind: PinnedItemKind; key: string; label: string }) => boolean;
  unpinItem: (kind: PinnedItemKind, key: string) => void;
  remember: (key: string, value: unknown) => Promise<void>;
  recall: <T = unknown>(key: string) => Promise<T | null>;
}

const WorkbenchContext = createContext<WorkbenchContextValue | null>(null);

export const WorkbenchProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [ready, setReady] = useState(false);
  const [connectionId, setConnectionId] = useState('');
  const [connectionName, setConnectionName] = useState('Jenkins');
  const [locale, setLocale] = useState<LocaleKey>('zh-CN');
  const [hostAppearance, setHostAppearance] = useState<'light' | 'dark'>(() => readHostAppearance().appearance);
  const [themeMode, setThemeModeState] = useState<ThemeMode>('auto');
  const [themeTokens, setThemeTokens] = useState<Record<string, string>>({});
  const isDark = themeMode === 'auto' ? hostAppearance === 'dark' : themeMode === 'dark';
  const [refreshTick, setRefreshTick] = useState(0);
  const [status, setStatus] = useState<ConnectionStatus | null>(null);
  const [statusError, setStatusError] = useState('');
  const [views, setViews] = useState<ViewSummary[]>([]);
  const [pendingJobFilter, setPendingJobFilter] = useState<PendingJobFilter | null>(null);
  const [consoleTarget, setConsoleTarget] = useState<PendingConsoleTarget | null>(null);
  const [detailTarget, setDetailTarget] = useState<string | null>(null);
  const [triggerTarget, setTriggerTarget] = useState<string | null>(null);
  const [pinnedItems, setPinnedItems] = useState<PinnedItem[]>([]);

  const applyHostTheme = useCallback((explicit?: string | { appearance?: string; tokens?: Record<string, string> }) => {
    const resolved = readHostAppearance(explicit);
    setHostAppearance(resolved.appearance);
    if (resolved.tokens) setThemeTokens(resolved.tokens);
  }, []);

  const setThemeMode = useCallback((mode: ThemeMode) => {
    setThemeModeState(mode);
    void storageSet('global:themeMode', mode);
  }, []);

  useEffect(() => {
    const attr = isDark ? 'dark' : 'light';
    document.documentElement.setAttribute('data-jk-theme', attr);
    document.documentElement.style.colorScheme = attr;
  }, [isDark]);

  useEffect(() => {
    let mounted = true;
    void storageGet<ThemeMode>('global:themeMode').then((saved) => {
      if (!mounted) return;
      if (saved === 'auto' || saved === 'light' || saved === 'dark') {
        setThemeModeState(saved);
      }
    });

    waitForHost().then((init) => {
      if (!mounted) return;
      setLocale(normalizeLocale(init.locale));
      applyHostTheme(init.theme);
      const ctx = init.context || {};
      setConnectionId(String(ctx.connectionId || ''));
      setConnectionName(String(ctx.connectionName || 'Jenkins'));
      setReady(true);
    });

    const onEnv = (event: Event) => {
      const detail = (event as CustomEvent<{
        locale?: string;
        appearance?: string;
        theme?: string | { appearance?: string; tokens?: Record<string, string> };
      }>).detail;
      if (detail?.locale) setLocale(normalizeLocale(detail.locale));
      if (detail?.theme || detail?.appearance) {
        applyHostTheme(detail.theme ?? detail.appearance);
      } else {
        applyHostTheme();
      }
    };
    window.addEventListener('dbx-plugin-env', onEnv);

    const observer = typeof MutationObserver !== 'undefined'
      ? new MutationObserver(() => {
          if (!mounted) return;
          applyHostTheme();
        })
      : null;
    observer?.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-dbx-theme', 'class'],
    });

    const offEvent = window.dbxPlugin?.onEvent?.((evt) => {
      if (!mounted || !evt || typeof evt !== 'object') return;
      const rec = evt as {
        locale?: string;
        appearance?: string;
        theme?: string | { appearance?: string; tokens?: Record<string, string> };
        detail?: {
          locale?: string;
          appearance?: string;
          theme?: string | { appearance?: string; tokens?: Record<string, string> };
        };
      };
      const payload = rec.detail || rec;
      if (payload.locale) setLocale(normalizeLocale(payload.locale));
      if (payload.theme || payload.appearance) {
        applyHostTheme(payload.theme ?? payload.appearance);
      }
    });

    const media = typeof window.matchMedia === 'function'
      ? window.matchMedia('(prefers-color-scheme: dark)')
      : null;
    const onMediaChange = (e: MediaQueryListEvent) => {
      if (!mounted || hasExplicitHostTheme()) return;
      setHostAppearance(e.matches ? 'dark' : 'light');
    };
    media?.addEventListener?.('change', onMediaChange);

    const offCtx = window.dbxPlugin?.onContext?.((nextCtx) => {
      if (!mounted || !nextCtx) return;
      if (nextCtx.connectionId) setConnectionId(String(nextCtx.connectionId));
      if (nextCtx.connectionName) setConnectionName(String(nextCtx.connectionName));
    });

    return () => {
      mounted = false;
      window.removeEventListener('dbx-plugin-env', onEnv);
      observer?.disconnect();
      media?.removeEventListener?.('change', onMediaChange);
      offEvent?.();
      offCtx?.();
    };
  }, [applyHostTheme]);

  const reloadMeta = useCallback(async () => {
    if (!connectionId) return;
    setStatusError('');
    try {
      const [st, viewRes] = await Promise.all([
        invokeRPC<ConnectionStatus>('jenkins/status', { connectionId }),
        invokeRPC<{ items: ViewSummary[] }>('jenkins/views/list', { connectionId }).catch(() => ({ items: [] })),
      ]);
      setStatus(st);
      setViews(viewRes.items || []);
    } catch (err) {
      setStatusError(err instanceof Error ? err.message : String(err));
    }
  }, [connectionId]);

  useEffect(() => {
    if (ready && connectionId) {
      void reloadMeta();
    }
  }, [ready, connectionId, refreshTick, reloadMeta]);

  const triggerRefresh = useCallback(() => setRefreshTick((n) => n + 1), []);

  const reconnect = useCallback(async () => {
    if (!connectionId) return;
    const st = await invokeRPC<ConnectionStatus>('jenkins/reconnect', { connectionId });
    setStatus(st);
    triggerRefresh();
  }, [connectionId, triggerRefresh]);

  const openBuildConsole = useCallback((fullName: string, number: number) => {
    if (!fullName || number <= 0) return;
    setConsoleTarget({ fullName, number });
  }, []);

  const closeBuildConsole = useCallback(() => setConsoleTarget(null), []);

  const openJobDetail = useCallback((fullName: string) => {
    if (!fullName) return;
    setDetailTarget(fullName);
  }, []);

  const closeJobDetail = useCallback(() => setDetailTarget(null), []);

  const openTriggerBuild = useCallback((fullName: string) => {
    if (!fullName) return;
    setTriggerTarget(fullName);
  }, []);

  const closeTriggerBuild = useCallback(() => setTriggerTarget(null), []);

  const remember = useCallback(async (key: string, value: unknown) => {
    await storageSet(`${connectionId || 'global'}:${key}`, value);
  }, [connectionId]);

  const recall = useCallback(async <T = unknown>(key: string): Promise<T | null> => {
    return storageGet<T>(`${connectionId || 'global'}:${key}`);
  }, [connectionId]);

  useEffect(() => {
    if (!ready) return;
    let active = true;
    void recall(PINNED_STORAGE_KEY).then((raw) => {
      if (!active) return;
      setPinnedItems(normalizePinnedItems(raw));
    });
    return () => {
      active = false;
    };
  }, [ready, connectionId, recall]);

  const isPinned = useCallback(
    (kind: PinnedItemKind, key: string) => isItemPinned(pinnedItems, kind, key),
    [pinnedItems],
  );

  const togglePin = useCallback(
    (item: { kind: PinnedItemKind; key: string; label: string }) => {
      let nowPinned = false;
      setPinnedItems((prev) => {
        const res = togglePinnedItem(prev, item);
        nowPinned = res.pinned;
        void remember(PINNED_STORAGE_KEY, res.next);
        return res.next;
      });
      return nowPinned;
    },
    [remember],
  );

  const unpinItem = useCallback(
    (kind: PinnedItemKind, key: string) => {
      setPinnedItems((prev) => {
        const next = removePinnedItem(prev, kind, key);
        void remember(PINNED_STORAGE_KEY, next);
        return next;
      });
    },
    [remember],
  );

  const t = useMemo(() => getMessages(locale), [locale]);

  const value = useMemo<WorkbenchContextValue>(
    () => ({
      ready,
      connectionId,
      connectionName,
      locale,
      t,
      isDark,
      hostAppearance,
      themeMode,
      setThemeMode,
      themeTokens,
      refreshTick,
      triggerRefresh,
      status,
      statusError,
      views,
      reloadMeta,
      reconnect,
      pendingJobFilter,
      setPendingJobFilter,
      consoleTarget,
      openBuildConsole,
      closeBuildConsole,
      detailTarget,
      openJobDetail,
      closeJobDetail,
      triggerTarget,
      openTriggerBuild,
      closeTriggerBuild,
      pinnedItems,
      isPinned,
      togglePin,
      unpinItem,
      remember,
      recall,
    }),
    [
      ready,
      connectionId,
      connectionName,
      locale,
      t,
      isDark,
      hostAppearance,
      themeMode,
      setThemeMode,
      themeTokens,
      refreshTick,
      triggerRefresh,
      status,
      statusError,
      views,
      reloadMeta,
      reconnect,
      pendingJobFilter,
      consoleTarget,
      openBuildConsole,
      closeBuildConsole,
      detailTarget,
      openJobDetail,
      closeJobDetail,
      triggerTarget,
      openTriggerBuild,
      closeTriggerBuild,
      pinnedItems,
      isPinned,
      togglePin,
      unpinItem,
      remember,
      recall,
    ],
  );

  return <WorkbenchContext.Provider value={value}>{children}</WorkbenchContext.Provider>;
};

export function useWorkbench(): WorkbenchContextValue {
  const ctx = useContext(WorkbenchContext);
  if (!ctx) throw new Error('useWorkbench must be used inside WorkbenchProvider');
  return ctx;
}
