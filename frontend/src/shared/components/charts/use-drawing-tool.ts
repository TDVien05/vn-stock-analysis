import { useState } from 'react';
import {
  channelPoint,
  indexOfTime,
  moveDrawing,
  movePoint,
  TOOL_POINTS,
  type Drawing,
  type DrawingKind,
  type DrawingPoint,
} from './drawings';

/** Pointer travel before a press counts as a drag. */
export const DRAG_PX = 3;

/** What drawing needs to know about the chart as it is shown now. */
export interface DrawingView {
  /** Times of all candles, not only the visible ones. */
  times: number[];
  /** Index of the first visible candle. */
  start: number;
  /** Visible candles. */
  candles: { close: number }[];
  slot: number;
  /** The price pane. */
  left: number;
  top: number;
  width: number;
  height: number;
  /** x of an index in the window; fractional and outside values are fine. */
  x: (i: number) => number;
  y: (price: number) => number;
  priceAt: (y: number) => number;
  /** Moves the window by one bar. */
  pan: (bars: number) => void;
}

interface Drag {
  pointerId: number;
  from: Drawing;
  to: Drawing;
  /** The dragged point; null moves the whole drawing. */
  handle: number | null;
  at: DrawingPoint;
  clientX: number;
  clientY: number;
  moved: boolean;
}

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

/**
 * State of drawing on the chart: the chosen tool, the draft, the selection, a drag and the keyboard marker.
 * The draft is its fixed points plus a last one that follows the pointer.
 */
export function useDrawingTool(drawings: Drawing[], onChange: ((d: Drawing[]) => void) | undefined, view: DrawingView) {
  const [tool, setToolState] = useState<DrawingKind | null>(null);
  const [draft, setDraft] = useState<DrawingPoint[] | null>(null);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [drag, setDrag] = useState<Drag | null>(null);
  const [marker, setMarker] = useState<DrawingPoint | null>(null);
  const { times, start, candles } = view;

  const setTool = (kind: DrawingKind | null) => {
    setToolState(kind);
    setDraft(null);
    setMarker(null);
    setSelectedId(null);
  };
  const select = (id: string | null) => {
    setTool(null);
    setSelectedId(id);
  };
  const remove = (id: string) => {
    onChange?.(drawings.filter((d) => d.id !== id));
    if (selectedId === id) setSelectedId(null);
  };
  const clear = () => {
    onChange?.([]);
    setSelectedId(null);
  };

  const screen = (p: DrawingPoint) => ({ x: view.x(indexOfTime(times, p.time) - start), y: view.y(p.price) });

  const follow = (points: DrawingPoint[], p: DrawingPoint) => {
    const last =
      points.length === 3
        ? channelPoint(times, points[0], points[1], { index: indexOfTime(times, p.time), price: p.price })
        : p;
    return [...points.slice(0, -1), last];
  };

  const commit = (kind: DrawingKind, points: DrawingPoint[]) => {
    // crypto.randomUUID() does not exist on plain http.
    const id = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
    onChange?.([...drawings, { id, kind, points }]);
    setTool(null);
    setSelectedId(id);
  };

  /** A button or Enter going down. Returns the draft, so Enter can release it at once. */
  const press = (p: DrawingPoint) => {
    const next = draft ? follow(draft, p) : tool === 'level' ? [p] : [p, p];
    setDraft(next);
    return next;
  };
  const release = (p: DrawingPoint, from = draft) => {
    if (!tool || !from) return;
    const next = follow(from, p);
    if (next.length !== 2) return commit(tool, next); // a level, or the channel's parallel
    const a = screen(next[0]);
    const b = screen(next[1]);
    if (Math.hypot(b.x - a.x, b.y - a.y) <= DRAG_PX) return setDraft(next); // wait for a second press
    if (TOOL_POINTS[tool] === 2) return commit(tool, next);
    setDraft(follow([...next, p], p));
  };
  const move = (p: DrawingPoint) => {
    setMarker(null);
    if (draft) setDraft(follow(draft, p));
  };
  const cancel = () => setDraft(null);

  const dragStart = (d: Drawing, handle: number | null, at: DrawingPoint, pointerId: number, clientX: number, clientY: number) => {
    setSelectedId(d.id);
    setDrag({ pointerId, from: d, to: d, handle, at, clientX, clientY, moved: false });
  };
  const dragged = (p: DrawingPoint, clientX: number, clientY: number): Drag | null => {
    if (!drag) return null;
    const moved = drag.moved || Math.hypot(clientX - drag.clientX, clientY - drag.clientY) > DRAG_PX;
    if (!moved) return drag;
    const to =
      drag.handle === null
        ? moveDrawing(drag.from, times, indexOfTime(times, p.time) - indexOfTime(times, drag.at.time), p.price - drag.at.price)
        : movePoint(drag.from, drag.handle, p);
    return { ...drag, to, moved };
  };
  const dragTo = (p: DrawingPoint, clientX: number, clientY: number) => setDrag(dragged(p, clientX, clientY));
  const dragEnd = (p: DrawingPoint, clientX: number, clientY: number) => {
    const end = dragged(p, clientX, clientY);
    setDrag(null);
    if (end?.moved) onChange?.(drawings.map((d) => (d.id === end.to.id ? end.to : d)));
  };
  const dragCancel = () => setDrag(null);

  /** Keys of the drawing tools. True: handled, the chart must not act on it. */
  const onKey = (key: string, hover: number | null): boolean => {
    if (!tool) {
      if ((key === 'Delete' || key === 'Backspace') && selectedId) {
        remove(selectedId);
        return true;
      }
      if (key === 'Escape') setSelectedId(null);
      return false;
    }
    if (key === 'Escape') {
      if (draft) cancel();
      else setTool(null);
      return true;
    }
    const last = candles.length - 1;
    const first = hover ?? last;
    const from = marker ?? { time: times[start + first], price: candles[first].close };
    if (key === 'Enter') {
      setMarker(from);
      release(from, press(from));
      return true;
    }
    const dx = key === 'ArrowLeft' ? -1 : key === 'ArrowRight' ? 1 : 0;
    const dy = key === 'ArrowUp' ? 1 : key === 'ArrowDown' ? -1 : 0;
    if (!dx && !dy) return false;
    // The window may have been zoomed or panned away from the marker.
    const at = clamp(Math.round(indexOfTime(times, from.time)), start, start + last);
    const index = clamp(at + dx, 0, times.length - 1);
    if (index < start || index > start + last) view.pan(dx);
    const lo = view.priceAt(view.top + view.height);
    const hi = view.priceAt(view.top);
    const next = { time: times[index], price: clamp(from.price + dy * (hi - lo) * 0.01, lo, hi) };
    setMarker(next);
    if (draft) setDraft(follow(draft, next));
    return true;
  };

  return {
    tool,
    setTool,
    draft,
    selectedId,
    setSelectedId,
    select,
    remove,
    clear,
    drag,
    marker,
    press,
    release,
    move,
    cancel,
    dragStart,
    dragTo,
    dragEnd,
    dragCancel,
    onKey,
  };
}
