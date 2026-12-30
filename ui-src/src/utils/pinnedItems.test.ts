import { describe, expect, it } from 'vitest';
import {
  isItemPinned,
  normalizePinnedItems,
  removePinnedItem,
  togglePinnedItem,
} from './pinnedItems';

describe('pinnedItems helpers', () => {
  it('toggles pinning on and off and prepends newest item', () => {
    const step1 = togglePinnedItem([], { kind: 'view', key: '1.测试环境', label: '1.测试环境' }, 100);
    expect(step1.pinned).toBe(true);
    expect(step1.next).toHaveLength(1);
    expect(isItemPinned(step1.next, 'view', '1.测试环境')).toBe(true);

    const step2 = togglePinnedItem(
      step1.next,
      { kind: 'job', key: 'prod/order-api', label: 'order-api' },
      200,
    );
    expect(step2.pinned).toBe(true);
    expect(step2.next[0].key).toBe('prod/order-api');

    const step3 = togglePinnedItem(
      step2.next,
      { kind: 'view', key: '1.测试环境', label: '1.测试环境' },
      300,
    );
    expect(step3.pinned).toBe(false);
    expect(step3.next).toHaveLength(1);
    expect(isItemPinned(step3.next, 'view', '1.测试环境')).toBe(false);
  });

  it('removes items strictly by kind + key', () => {
    const initial = [
      { kind: 'view' as const, key: 'web', label: 'web', pinnedAt: 1 },
      { kind: 'job' as const, key: 'web', label: 'web', pinnedAt: 2 },
    ];
    const next = removePinnedItem(initial, 'view', 'web');
    expect(next).toEqual([{ kind: 'job', key: 'web', label: 'web', pinnedAt: 2 }]);
  });

  it('sanitizes malformed persisted payloads and deduplicates', () => {
    const normalized = normalizePinnedItems([
      null,
      'invalid',
      { kind: 'other', key: 'x' },
      { kind: 'job', key: '   ' },
      { kind: 'job', key: 'prod/app', label: '' },
      { kind: 'job', key: 'prod/app', label: 'Duplicate' },
      { kind: 'view', key: 'Test', label: 'Test', pinnedAt: 42 },
    ]);
    expect(normalized).toEqual([
      { kind: 'job', key: 'prod/app', label: 'prod/app', pinnedAt: 0 },
      { kind: 'view', key: 'Test', label: 'Test', pinnedAt: 42 },
    ]);
    expect(normalizePinnedItems(undefined)).toEqual([]);
  });
});
