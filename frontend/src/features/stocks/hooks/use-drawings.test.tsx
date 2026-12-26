import { act, renderHook } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Drawing } from '@/shared/components/charts/drawings';
import { useDrawings } from './use-drawings';

const session = vi.hoisted(() => ({ user: { id: 'u1' } as { id: string } | null }));
vi.mock('@/features/auth', () => ({ useSession: () => ({ user: session.user }) }));

// Each test uses its own symbol: the hook keeps a module-level memory of what it wrote.
let n = 0;
const symbol = () => `T${++n}`;
const line = (id: string): Drawing => ({ id, kind: 'trend', points: [{ time: 1, price: 2 }, { time: 3, price: 4 }] });
const keyOf = (user: string, sym: string) => `drawings:${user}:${sym}`;

afterEach(() => {
  session.user = { id: 'u1' };
  localStorage.clear();
  vi.restoreAllMocks();
});

describe('useDrawings', () => {
  it('stores drawings per user and per symbol', () => {
    const sym = symbol();
    const { result } = renderHook(() => useDrawings(sym));
    act(() => result.current.setDrawings([line('a')]));

    expect(result.current.drawings).toEqual([line('a')]);
    expect(JSON.parse(localStorage.getItem(keyOf('u1', sym))!)).toEqual([line('a')]);
  });

  it('another user or another symbol sees nothing', () => {
    const sym = symbol();
    const { result, rerender } = renderHook(() => useDrawings(sym));
    act(() => result.current.setDrawings([line('a')]));

    session.user = { id: 'u2' };
    rerender();
    expect(result.current.drawings).toEqual([]);

    session.user = { id: 'u1' };
    rerender();
    expect(result.current.drawings).toEqual([line('a')]);

    const otherSymbol = symbol();
    const other = renderHook(() => useDrawings(otherSymbol));
    expect(other.result.current.drawings).toEqual([]);
  });

  it('survives a remount through localStorage', () => {
    const sym = symbol();
    const first = renderHook(() => useDrawings(sym));
    act(() => first.result.current.setDrawings([line('a')]));
    first.unmount();

    // Forget the in-memory copy: a new page load only has localStorage.
    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: null }));
    });
    const again = renderHook(() => useDrawings(sym));
    expect(again.result.current.drawings).toEqual([line('a')]);
  });

  it('removing the last drawing removes the stored key', () => {
    const sym = symbol();
    const { result } = renderHook(() => useDrawings(sym));
    act(() => result.current.setDrawings([line('a')]));
    act(() => result.current.setDrawings([]));

    expect(localStorage.getItem(keyOf('u1', sym))).toBeNull();
    expect(result.current.drawings).toEqual([]);
  });

  it('when storage refuses the write, reports not saved but still returns the drawings', () => {
    const spy = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new DOMException('quota exceeded', 'QuotaExceededError');
    });
    const sym = symbol();
    const { result } = renderHook(() => useDrawings(sym));
    act(() => result.current.setDrawings([line('a')]));

    expect(spy).toHaveBeenCalledTimes(1);
    expect(result.current.saved).toBe(false);
    expect(result.current.drawings).toEqual([line('a')]);
  });

  it('refreshes when another tab writes the key', () => {
    const sym = symbol();
    const { result } = renderHook(() => useDrawings(sym));
    act(() => result.current.setDrawings([line('a')]));

    const other = JSON.stringify([line('b')]);
    localStorage.setItem(keyOf('u1', sym), other);
    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: keyOf('u1', sym), newValue: other }));
    });
    expect(result.current.drawings).toEqual([line('b')]);
  });
});
