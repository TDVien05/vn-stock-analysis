import { useMemo, useSyncExternalStore } from 'react';
import { useSession } from '@/features/auth';
import { parseDrawings, type Drawing } from '@/shared/components/charts/drawings';

// Memory sits in front of localStorage, so drawings stay usable when the browser refuses to store them.
const memory = new Map<string, string>();
const unsaved = new Set<string>();
const listeners = new Set<() => void>();
const notify = () => listeners.forEach((l) => l());

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => void listeners.delete(listener);
};

// Another tab wrote: drop what this one holds. Module level, so keys not on screen are dropped too.
if (typeof window !== 'undefined') {
  window.addEventListener('storage', (e) => {
    if (e.key === null) {
      memory.clear();
      unsaved.clear();
    } else {
      memory.delete(e.key);
      unsaved.delete(e.key);
    }
    notify();
  });
}

function read(key: string): string | null {
  const held = memory.get(key);
  if (held !== undefined) return held;
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, drawings: Drawing[]) {
  const raw = JSON.stringify(drawings);
  memory.set(key, raw);
  try {
    if (drawings.length) localStorage.setItem(key, raw);
    else localStorage.removeItem(key);
    unsaved.delete(key);
  } catch {
    unsaved.add(key);
  }
  notify();
}

/** Chart drawings of one symbol, kept per user in this browser. */
export function useDrawings(symbol: string) {
  const { user } = useSession();
  const key = `drawings:${user?.id ?? 'guest'}:${symbol}`;
  const raw = useSyncExternalStore(subscribe, () => read(key), () => null);
  const saved = useSyncExternalStore(subscribe, () => !unsaved.has(key), () => true);
  const drawings = useMemo(() => parseDrawings(raw), [raw]);
  return { drawings, saved, setDrawings: (next: Drawing[]) => write(key, next) };
}
