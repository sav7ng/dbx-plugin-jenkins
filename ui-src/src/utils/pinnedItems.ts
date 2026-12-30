export type PinnedItemKind = 'view' | 'job';

export interface PinnedItem {
  kind: PinnedItemKind;
  key: string;
  label: string;
  pinnedAt: number;
}

export const PINNED_STORAGE_KEY = 'pinned:items:v1';

export function normalizePinnedItems(raw: unknown): PinnedItem[] {
  if (!Array.isArray(raw)) return [];
  const seen = new Set<string>();
  const out: PinnedItem[] = [];
  for (const item of raw) {
    if (!item || typeof item !== 'object') continue;
    const rec = item as Partial<PinnedItem>;
    if (rec.kind !== 'view' && rec.kind !== 'job') continue;
    const key = typeof rec.key === 'string' ? rec.key.trim() : '';
    if (!key) continue;
    const id = `${rec.kind}:${key}`;
    if (seen.has(id)) continue;
    seen.add(id);
    const label = typeof rec.label === 'string' && rec.label.trim() ? rec.label.trim() : key;
    const pinnedAt = typeof rec.pinnedAt === 'number' && Number.isFinite(rec.pinnedAt) ? rec.pinnedAt : 0;
    out.push({ kind: rec.kind, key, label, pinnedAt });
  }
  return out;
}

export function isItemPinned(list: PinnedItem[], kind: PinnedItemKind, key: string): boolean {
  const k = key.trim();
  return list.some((item) => item.kind === kind && item.key === k);
}

export function togglePinnedItem(
  list: PinnedItem[],
  target: { kind: PinnedItemKind; key: string; label: string },
  now = Date.now(),
): { next: PinnedItem[]; pinned: boolean } {
  const key = target.key.trim();
  if (!key) return { next: list, pinned: false };
  const exists = isItemPinned(list, target.kind, key);
  if (exists) {
    return {
      next: list.filter((it) => !(it.kind === target.kind && it.key === key)),
      pinned: false,
    };
  }
  const label = target.label.trim() || key;
  return {
    next: [{ kind: target.kind, key, label, pinnedAt: now }, ...list],
    pinned: true,
  };
}

export function removePinnedItem(list: PinnedItem[], kind: PinnedItemKind, key: string): PinnedItem[] {
  const k = key.trim();
  return list.filter((it) => !(it.kind === kind && it.key === k));
}
