import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import {
  hasExplicitHostTheme,
  invokeRPC,
  listOwnedConnections,
  readHostAppearance,
  reopenOwnedConnection,
  setWorkbenchTitle,
  storageGet,
  storageSet,
  waitForHost,
  type OwnedConnectionSummary,
} from '../bridge/dbx';
import { getMessages, normalizeLocale } from '../i18n/messages';
import type { LocaleKey, Messages } from '../i18n/messages';
import type { ConnectionStatus, ViewSummary } from '../types/jenkins';
import { LAST_CONNECTION_STORAGE_KEY, resolveInitialConnection } from '../utils/connectionSelection';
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
  availableConnections: OwnedConnectionSummary[];
  connectionsLoading: boolean;
  connectingConnectionId: string;
  connectError: string;
  refreshConnections: () => Promise<OwnedConnectionSummary[]>;
  selectConnection: (targetId: string, opts?: { name?: string; forceReconnect?: boolean }) => Promise<void>;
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
  const [availableConnections, setAvailableConnections] = useState<OwnedConnectionSummary[]>([]);
  const [connectionsLoading, setConnectionsLoading] = useState(false);
  const [connectingConnectionId, setConnectingConnectionId] = useState('');
  const [connectError, setConnectError] = useState('');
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
  const mountedRef = useRef(true);
  const connectSeqRef = useRef(0);
  const connectionIdRef = useRef('');
  connectionIdRef.current = connectionId;
  const availableConnectionsRef = useRef<OwnedConnectionSummary[]>([]);
  availableConnectionsRef.current = availableConnections;

  const resetScopedState = useCallback(() => {
    setStatus(null);
    setStatusError('');
    setViews([]);
    setPendingJobFilter(null);
    setConsoleTarget(null);
    setDetailTarget(null);
    setTriggerTarget(null);
  }, []);

  const activateConnection = useCallback((id: string, name?: string) => {
    const trimmed = String(id || '').trim();
    if (!trimmed) return;
    const known = availableConnectionsRef.current.find((c) => c.id === trimmed);
    const resolvedName = (name || known?.name || 'Jenkins').trim() || 'Jenkins';
    if (trimmed !== connectionIdRef.current) {
      resetScopedState();
    }
    connectionIdRef.current = trimmed;
    setConnectionId(trimmed);
    setConnectionName(resolvedName);
    setConnectError('');
    void storageSet(LAST_CONNECTION_STORAGE_KEY, trimmed);
    void setWorkbenchTitle(resolvedName);
  }, [resetScopedState]);

  const selectConnection = useCallback(async (targetId: string, opts?: { name?: string; forceReconnect?: boolean }) => {
    const trimmed = String(targetId || '').trim();
    if (!trimmed) return;
    const seq = ++connectSeqRef.current;
    const known = availableConnectionsRef.current.find((c) => c.id === trimmed);
    const displayName = (opts?.name || known?.name || 'Jenkins').trim() || 'Jenkins';

    if (known?.connected && !opts?.forceReconnect) {
      activateConnection(trimmed, displayName);
      if (mountedRef.current && seq === connectSeqRef.current) {
        setConnectingConnectionId('');
      }
      return;
    }

    setConnectError('');
    setConnectingConnectionId(trimmed);
    try {
      await reopenOwnedConnection(trimmed);
      if (!mountedRef.current || seq !== connectSeqRef.current) return;
      const updated = availableConnectionsRef.current.map((item) =>
        item.id === trimmed ? { ...item, connected: true } : item,
      );
      availableConnectionsRef.current = updated;
      setAvailableConnections(updated);
      activateConnection(trimmed, displayName);
      void listOwnedConnections().then((fresh) => {
        if (!mountedRef.current || seq !== connectSeqRef.current || fresh.length === 0) return;
        availableConnectionsRef.current = fresh;
        setAvailableConnections(fresh);
      });
    } catch (err) {
      if (!mountedRef.current || seq !== connectSeqRef.current) return;
      setConnectError(err instanceof Error ? err.message : String(err));
    } finally {
      if (mountedRef.current && seq === connectSeqRef.current) {
        setConnectingConnectionId('');
      }
    }
  }, [activateConnection]);

  const fetchConnections = useCallback(async (autoSelect: boolean): Promise<OwnedConnectionSummary[]> => {
    if (mountedRef.current) setConnectionsLoading(true);
    try {
      const list = await listOwnedConnections();
      if (!mountedRef.current) return list;
      availableConnectionsRef.current = list;
      setAvailableConnections(list);
      if (autoSelect && !connectionIdRef.current) {
        const lastId = await storageGet<string>(LAST_CONNECTION_STORAGE_KEY);
        if (!mountedRef.current || connectionIdRef.current) return list;
        const resolution = resolveInitialConnection(list, lastId);
        if (resolution.mode === 'ready') {
          activateConnection(resolution.target.id, resolution.target.name);
        } else if (resolution.mode === 'auto-connect') {
          await selectConnection(resolution.target.id, { name: resolution.target.name });
        }
      }
      return list;
    } finally {
      if (mountedRef.current) setConnectionsLoading(false);
    }
  }, [activateConnection, selectConnection]);

  const refreshConnections = useCallback(async () => fetchConnections(false), [fetchConnections]);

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
    mountedRef.current = true;
    void storageGet<ThemeMode>('global:themeMode').then((saved) => {
      if (!mountedRef.current) return;
      if (saved === 'auto' || saved === 'light' || saved === 'dark') {
        setThemeModeState(saved);
      }
    });

    waitForHost().then((init) => {
      if (!mountedRef.current) return;
      setLocale(normalizeLocale(init.locale));
      applyHostTheme(init.theme);
      const ctx = init.context || {};
      const cid = String(ctx.connectionId || '').trim();
      if (cid) {
        activateConnection(cid, String(ctx.connectionName || 'Jenkins'));
        setReady(true);
        void fetchConnections(false);
      } else {
        setConnectionName('Jenkins');
        setReady(true);
        void fetchConnections(true);
      }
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
          if (!mountedRef.current) return;
          applyHostTheme();
        })
      : null;
    observer?.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-dbx-theme', 'class'],
    });

    const offEvent = window.dbxPlugin?.onEvent?.((evt) => {
      if (!mountedRef.current || !evt || typeof evt !== 'object') return;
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
      if (!mountedRef.current || hasExplicitHostTheme()) return;
      setHostAppearance(e.matches ? 'dark' : 'light');
    };
    media?.addEventListener?.('change', onMediaChange);

    const offCtx = window.dbxPlugin?.onContext?.((nextCtx) => {
      if (!mountedRef.current || !nextCtx) return;
      const nextId = String(nextCtx.connectionId || '').trim();
      const nextName = nextCtx.connectionName ? String(nextCtx.connectionName).trim() : undefined;
      if (nextId) {
        activateConnection(nextId, nextName);
        void fetchConnections(false);
      } else if (nextName) {
        setConnectionName(nextName);
      }
    });

    return () => {
      mountedRef.current = false;
      window.removeEventListener('dbx-plugin-env', onEnv);
      observer?.disconnect();
      media?.removeEventListener?.('change', onMediaChange);
      offEvent?.();
      offCtx?.();
    };
  }, [activateConnection, applyHostTheme, fetchConnections]);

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
      availableConnections,
      connectionsLoading,
      connectingConnectionId,
      connectError,
      refreshConnections,
      selectConnection,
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
      availableConnections,
      connectionsLoading,
      connectingConnectionId,
      connectError,
      refreshConnections,
      selectConnection,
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
