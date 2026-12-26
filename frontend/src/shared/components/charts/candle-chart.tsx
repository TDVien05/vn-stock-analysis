'use client';

import { Minus, Plus, RotateCcw } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Fragment, useEffect, useId, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react';
import { formatCompact, formatDate, formatNumber, formatSigned } from '@/shared/utils/format';
import { labelIndexes, niceTicks, panWindow, zoomWindow, type ChartWindow } from './chart-math';
import { DrawingLayer } from './drawing-layer';
import { DrawingHint, DrawingList, DrawingToolbar } from './drawing-toolbar';
import type { Drawing, DrawingKind } from './drawings';
import { trendAt, type IndicatorData, type Series } from './indicators';
import { DRAG_PX, useDrawingTool, type DrawingView } from './use-drawing-tool';

export interface CandlePoint {
  /** Unix seconds. */
  time: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

const PAD = { top: 8, right: 56, left: 4, axis: 24 };
const PRICE_H = 320;
const RSI_H = 88;
const MACD_H = 104;
const GAP = 12;
/** One click or key press of zoom. */
const STEP = 0.75;

/** Candle colour follows the move inside the bar; colour is backed by the tooltip's signed values. */
function candleColor(c: CandlePoint): string {
  return c.close > c.open
    ? 'var(--color-price-up)'
    : c.close < c.open
      ? 'var(--color-price-down)'
      : 'var(--color-price-ref)';
}

function linePath(values: Series, x: (i: number) => number, y: (v: number) => number): string {
  let d = '';
  let pen = false;
  values.forEach((v, i) => {
    if (v === null) {
      pen = false;
      return;
    }
    d += `${pen ? 'L' : 'M'}${x(i).toFixed(1)} ${y(v).toFixed(1)}`;
    pen = true;
  });
  return d;
}

function sliceIndicators(all: IndicatorData, from: number, to: number): IndicatorData {
  const cut = (s: Series) => s.slice(from, to);
  return {
    ma20: all.ma20 && cut(all.ma20),
    ma50: all.ma50 && cut(all.ma50),
    bb: all.bb && { upper: cut(all.bb.upper), mid: cut(all.bb.mid), lower: cut(all.bb.lower) },
    rsi: all.rsi && cut(all.rsi),
    macd: all.macd && { macd: cut(all.macd.macd), signal: cut(all.macd.signal), hist: cut(all.macd.hist) },
    lines: all.lines?.map((l) => ({ ...l, i1: l.i1 - from, i2: l.i2 - from })),
  };
}

/**
 * Candlestick chart as plain SVG (DESIGN.md B8): candles, volume, optional overlays (MA, Bollinger) and
 * optional RSI / MACD panes sharing one time axis. Hover or arrow keys show a tooltip.
 * Zoom with the wheel, a pinch, the buttons or +/-; drag to move through history. It opens on the last
 * `initialBars` candles (give it a new `key` to go back there). Indicator arrays must be aligned 1:1
 * with `candles`. With `onDrawingsChange` the user can draw on the price pane.
 */
export function CandleChart({
  candles: all,
  indicators: allIndicators,
  initialBars = Infinity,
  dateOptions,
  locale,
  ariaLabel,
  drawings = [],
  onDrawingsChange,
}: {
  candles: CandlePoint[];
  indicators: IndicatorData;
  initialBars?: number;
  /** How a bar is dated (axis and tooltip) when it stands for a month or a year. */
  dateOptions?: Intl.DateTimeFormatOptions;
  locale: string;
  ariaLabel: string;
  drawings?: Drawing[];
  onDrawingsChange?: (d: Drawing[]) => void;
}) {
  const t = useTranslations('common.chartZoom');
  const clipId = useId();
  const wrapRef = useRef<HTMLDivElement>(null);
  const svgRef = useRef<SVGSVGElement>(null);
  const [width, setWidth] = useState(0);
  const [hover, setHover] = useState<number | null>(null);
  // null: the opening view. endTime null: follow the newest candle as live data arrives.
  const [view, setView] = useState<{ count: number; endTime: number | null } | null>(null);
  const [dragging, setDragging] = useState(false);
  const pointers = useRef(new Map<number, number>());
  const gesture = useRef<{ x: number; spread: number; win: ChartWindow; moved: boolean } | null>(null);

  const total = all.length;
  const count = Math.min(total, view?.count ?? initialBars);
  let end = total;
  if (view && view.endTime !== null) {
    while (end > 0 && all[end - 1].time > view.endTime) end--;
  }
  const win: ChartWindow = panWindow({ start: end - count, count }, 0, total);
  const candles = all.slice(win.start, win.start + win.count);
  const indicators = sliceIndicators(allIndicators, win.start, win.start + win.count);

  const show = (w: ChartWindow) => {
    if (w.start === win.start && w.count === win.count) return;
    setHover(null);
    setView({ count: w.count, endTime: w.start + w.count >= total ? null : all[w.start + w.count - 1].time });
  };
  const zoom = (factor: number, anchor = 1) => show(zoomWindow(win, factor, anchor, total));
  const reset = () => {
    setHover(null);
    setView(null);
  };

  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const ro = new ResizeObserver(([entry]) => setWidth(Math.floor(entry.contentRect.width)));
    ro.observe(el);
    // Browsers ignore `touch-action` on shapes inside an svg: stop the page scrolling under a drawing here.
    const onTouch = (e: TouchEvent) => {
      if ((e.target as Element).closest('[data-drawing]')) e.preventDefault();
    };
    el.addEventListener('touchstart', onTouch, { passive: false });
    return () => {
      ro.disconnect();
      el.removeEventListener('touchstart', onTouch);
    };
  }, []);

  const n = candles.length;
  const plotW = Math.max(0, width - PAD.left - PAD.right);
  const slot = n ? plotW / n : 0;
  const bodyW = Math.max(1, Math.min(40, slot * 0.7));
  const x = (i: number) => PAD.left + (i + 0.5) * slot;

  const { ma20, ma50, bb, rsi, macd, lines } = indicators;

  // Layout: price pane, then optional RSI and MACD panes, then the time axis.
  const priceTop = PAD.top;
  const priceBottom = priceTop + PRICE_H;
  const rsiTop = priceBottom + GAP;
  const rsiBottom = rsiTop + RSI_H;
  const macdTop = (rsi ? rsiBottom : priceBottom) + GAP;
  const macdBottom = macdTop + MACD_H;
  const lastBottom = macd ? macdBottom : rsi ? rsiBottom : priceBottom;
  const height = lastBottom + PAD.axis;

  // Price scale covers candles and (when shown) the Bollinger bands.
  let lo = Infinity;
  let hi = -Infinity;
  candles.forEach((c, i) => {
    lo = Math.min(lo, c.low, bb?.lower[i] ?? Infinity);
    hi = Math.max(hi, c.high, bb?.upper[i] ?? -Infinity);
  });
  if (!(hi > lo)) {
    lo = (Number.isFinite(lo) ? lo : 0) - 1;
    hi = (Number.isFinite(hi) ? hi : 0) + 1;
  }
  const pad = (hi - lo) * 0.06;
  const yMin = lo - pad;
  const yMax = hi + pad;
  const y = (v: number) => priceTop + (1 - (v - yMin) / (yMax - yMin)) * PRICE_H;

  const maxVol = Math.max(1, ...candles.map((c) => c.volume));
  const volH = PRICE_H * 0.16;

  const ready = width > 0 && n > 0;
  const ticks = ready ? niceTicks(yMin, yMax, 5) : [];
  const spanDays = n > 1 ? (candles[n - 1].time - candles[0].time) / 86400 : 0;
  const xOpts: Intl.DateTimeFormatOptions =
    dateOptions ?? (spanDays > 200 ? { month: 'short', year: '2-digit' } : { day: 'numeric', month: 'short' });
  const xLabels = ready ? labelIndexes(n, width < 520 ? 3 : 6) : [];

  const hasMacd = macd ? macd.macd.some((v) => v !== null) : false;
  const macdVals = macd
    ? [...macd.macd, ...macd.signal, ...macd.hist].filter((v): v is number => v !== null)
    : [];
  const macdAbs = Math.max(1e-9, ...macdVals.map(Math.abs)) * 1.1;
  const yMacd = (v: number) => macdTop + (1 - (v + macdAbs) / (2 * macdAbs)) * MACD_H;
  const yRsi = (v: number) => rsiTop + (1 - v / 100) * RSI_H;

  const drawingView: DrawingView = {
    times: all.map((k) => k.time),
    start: win.start,
    candles,
    slot,
    left: PAD.left,
    top: priceTop,
    width: plotW,
    height: PRICE_H,
    x,
    y,
    priceAt: (py) => yMin + (1 - (py - priceTop) / PRICE_H) * (yMax - yMin),
    pan: (bars) => show(panWindow(win, bars, total)),
  };
  const draw = useDrawingTool(drawings, onDrawingsChange, drawingView);
  /** The tooltip and crosshair give way to drawing. */
  const tip = draw.tool || draw.drag ? null : hover;
  const chooseTool = (kind: DrawingKind | null) => {
    draw.setTool(kind);
    setHover(null);
    if (kind) svgRef.current?.focus({ preventScroll: true });
  };
  // The pressed delete button goes away with its row: put the focus on the chart.
  const focusChart = () => svgRef.current?.focus({ preventScroll: true });
  const describe = (d: Drawing) =>
    d.kind === 'level'
      ? formatNumber(locale, d.points[0].price, 2)
      : `${formatDate(locale, d.points[0].time, dateOptions)} – ${formatDate(locale, d.points[1].time, dateOptions)}`;

  const indexAt = (clientX: number, left: number) =>
    slot > 0 ? Math.min(n - 1, Math.max(0, Math.floor((clientX - left - PAD.left) / slot))) : 0;
  /** Where a pointer is along the plot, 0 (left) to 1 (right). */
  const ratioAt = (clientX: number, left: number) =>
    plotW > 0 ? Math.min(1, Math.max(0, (clientX - left - PAD.left) / plotW)) : 1;

  const startGesture = () => {
    const xs = [...pointers.current.values()];
    gesture.current = xs.length
      ? {
          x: xs.reduce((a, b) => a + b, 0) / xs.length,
          spread: xs.length > 1 ? Math.abs(xs[0] - xs[1]) : 0,
          win,
          moved: xs.length > 1,
        }
      : null;
  };
  const onDown = (e: PointerEvent<SVGSVGElement>) => {
    if (e.pointerType === 'mouse' && e.button !== 0) return;
    e.currentTarget.setPointerCapture?.(e.pointerId);
    pointers.current.set(e.pointerId, e.clientX);
    startGesture();
  };
  const onUp = (e: PointerEvent<SVGSVGElement>) => {
    if (!pointers.current.delete(e.pointerId)) return;
    // A press on the empty chart that did not drag deselects the drawing.
    if (e.type === 'pointerup' && !gesture.current?.moved) draw.setSelectedId(null);
    startGesture(); // one finger may still be down after a pinch
    if (pointers.current.size === 0) setDragging(false);
  };
  const onMove = (e: PointerEvent<SVGSVGElement>) => {
    const left = e.currentTarget.getBoundingClientRect().left;
    const g = gesture.current;
    if (!g || !pointers.current.has(e.pointerId)) {
      setHover(indexAt(e.clientX, left));
      return;
    }
    pointers.current.set(e.pointerId, e.clientX);
    const xs = [...pointers.current.values()];
    const mid = xs.reduce((a, b) => a + b, 0) / xs.length;
    if (!g.moved && Math.abs(mid - g.x) < DRAG_PX) return;
    g.moved = true;
    setDragging(true);
    let next = g.win;
    if (xs.length > 1 && g.spread > 0) {
      const spread = Math.max(1, Math.abs(xs[0] - xs[1]));
      next = zoomWindow(next, g.spread / spread, ratioAt(g.x, left), total);
    }
    // Dragging right brings older candles into view.
    next = panWindow(next, -Math.round(((mid - g.x) / plotW) * next.count), total);
    show(next);
    setHover(null);
  };
  const onKey = (e: KeyboardEvent<SVGSVGElement>) => {
    if (onDrawingsChange && draw.onKey(e.key, hover)) setHover(null);
    else if (e.key === 'ArrowLeft') {
      if (hover === 0) show(panWindow(win, -1, total));
      setHover(Math.max(0, (hover ?? n) - 1));
    } else if (e.key === 'ArrowRight') {
      if (hover === n - 1) show(panWindow(win, 1, total));
      setHover(Math.min(n - 1, (hover ?? -1) + 1));
    } else if (e.key === '+' || e.key === '=') zoom(STEP);
    else if (e.key === '-') zoom(1 / STEP);
    else if (e.key === '0') reset();
    else if (e.key === 'Escape') setHover(null);
    else return;
    e.preventDefault();
  };

  // React's onWheel is passive, so it cannot stop the page from scrolling while the chart zooms.
  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      if (!ready) return;
      e.preventDefault();
      const unit = e.deltaMode === 1 ? 16 : 1;
      // Sideways scroll (trackpad, or shift + wheel) moves through history; otherwise zoom.
      const sideways = e.shiftKey ? e.deltaY || e.deltaX : e.deltaX;
      if (e.shiftKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) {
        const bars = slot > 0 ? Math.round((sideways * unit) / slot) : 0;
        show(panWindow(win, bars || Math.sign(sideways), total));
      } else if (e.deltaY !== 0) {
        zoom(Math.exp(e.deltaY * unit * 0.0015), ratioAt(e.clientX, el.getBoundingClientRect().left));
      }
    };
    el.addEventListener('wheel', onWheel, { passive: false });
    return () => el.removeEventListener('wheel', onWheel);
  });

  const c = tip !== null ? candles[tip] : null;
  const prev = tip !== null ? (all[win.start + tip - 1] ?? null) : null;
  const tipLeft = tip !== null ? Math.min(Math.max(x(tip) - 96, 0), Math.max(0, width - 192)) : 0;
  const f2 = (v: number | null | undefined) =>
    v === null || v === undefined ? '—' : formatNumber(locale, v, 2);

  const f3 = (v: number | null | undefined) =>
    v === null || v === undefined ? '—' : formatNumber(locale, v, 3);
  const label = 'fill-text-muted text-[11px]';

  const tool =
    'grid size-9 shrink-0 place-items-center rounded-md text-text-muted transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus disabled:opacity-40 sm:size-7 disabled:hover:bg-transparent';

  return (
    <div>
      {onDrawingsChange && (
        <div className="mb-2">
          <DrawingToolbar tool={draw.tool} onTool={chooseTool} />
        </div>
      )}
      <div className="mb-1 flex items-center justify-end gap-1">
        <p className="mr-auto text-xs text-text-muted">{draw.tool ? <DrawingHint tool={draw.tool} /> : t('hint')}</p>
        <button
          type="button"
          className={tool}
          aria-label={t('out')}
          title={t('out')}
          disabled={win.count >= total}
          onClick={() => zoom(1 / STEP)}
        >
          <Minus aria-hidden className="size-4" />
        </button>
        <button
          type="button"
          className={tool}
          aria-label={t('in')}
          title={t('in')}
          disabled={win.count <= Math.min(10, total)}
          onClick={() => zoom(STEP)}
        >
          <Plus aria-hidden className="size-4" />
        </button>
        <button
          type="button"
          className={tool}
          aria-label={t('reset')}
          title={t('reset')}
          disabled={view === null}
          onClick={reset}
        >
          <RotateCcw aria-hidden className="size-4" />
        </button>
      </div>
      <div
        ref={wrapRef}
        className="relative w-full"
        style={{ height: ready ? height : PRICE_H + PAD.top + PAD.axis }}
      >
        {ready && (
          <svg
            ref={svgRef}
            width={width}
            height={height}
            role="img"
            aria-label={ariaLabel}
            tabIndex={0}
            onPointerDown={onDown}
            onPointerMove={onMove}
            onPointerUp={onUp}
            onPointerCancel={onUp}
            onPointerLeave={() => setHover(null)}
            onDoubleClick={reset}
            onKeyDown={onKey}
            onBlur={() => setHover(null)}
            className={`${draw.tool ? 'touch-none' : 'touch-pan-y'} select-none rounded-lg outline-none focus-visible:outline-2 focus-visible:outline-focus ${dragging ? 'cursor-grabbing' : 'cursor-crosshair'}`}
          >
            {/* lines from outside the window must not leave the price pane */}
            <clipPath id={clipId}>
              <rect x={PAD.left} y={priceTop} width={plotW} height={PRICE_H} />
            </clipPath>
            {/* price grid + labels */}
            {ticks.map((t) => (
              <g key={t}>
                <line
                  x1={PAD.left}
                  x2={width - PAD.right}
                  y1={y(t)}
                  y2={y(t)}
                  stroke="var(--color-chart-grid)"
                />
                <text x={width - PAD.right + 8} y={y(t)} dominantBaseline="middle" className={`num ${label}`}>
                  {formatNumber(locale, t, 2)}
                </text>
              </g>
            ))}

            {/* volume, behind the candles */}
            {candles.map((k, i) => (
              <rect
                key={`v${k.time}`}
                x={x(i) - bodyW / 2}
                y={priceBottom - (k.volume / maxVol) * volH}
                width={bodyW}
                height={(k.volume / maxVol) * volH}
                fill="var(--color-text-muted)"
                opacity={0.22}
              />
            ))}

            {/* Bollinger band */}
            {bb && (
              <g clipPath={`url(#${clipId})`}>
                <path
                  d={linePath(bb.upper, x, y)}
                  fill="none"
                  stroke="var(--color-text-muted)"
                  strokeWidth={1}
                  strokeDasharray="2 3"
                />
                <path
                  d={linePath(bb.lower, x, y)}
                  fill="none"
                  stroke="var(--color-text-muted)"
                  strokeWidth={1}
                  strokeDasharray="2 3"
                />
                <path
                  d={linePath(bb.mid, x, y)}
                  fill="none"
                  stroke="var(--color-text-muted)"
                  strokeWidth={1}
                  strokeDasharray="6 3"
                />
              </g>
            )}

            {/* trend lines through the last two swing highs (resistance) / lows (support), drawn to the newest bar */}
            {lines && (
              <g clipPath={`url(#${clipId})`}>
                {lines.map((l) => {
                  const x1 = Math.max(0, l.i1);
                  return (
                    <line
                      key={l.kind}
                      x1={x(x1)}
                      y1={y(trendAt(l, x1))}
                      x2={x(n - 1)}
                      y2={y(trendAt(l, n - 1))}
                      stroke="var(--color-text)"
                      strokeOpacity={0.85}
                      strokeWidth={2}
                      strokeDasharray={l.kind === 'support' ? '2 4' : '10 5'}
                    />
                  );
                })}
              </g>
            )}

            {/* candles */}
            {candles.map((k, i) => {
              const col = candleColor(k);
              const top = y(Math.max(k.open, k.close));
              const bottom = y(Math.min(k.open, k.close));
              return (
                <g key={k.time}>
                  <line x1={x(i)} x2={x(i)} y1={y(k.high)} y2={y(k.low)} stroke={col} strokeWidth={1} />
                  <rect
                    x={x(i) - bodyW / 2}
                    y={top}
                    width={bodyW}
                    height={Math.max(1, bottom - top)}
                    fill={col}
                  />
                </g>
              );
            })}

            {/* moving averages */}
            <g clipPath={`url(#${clipId})`}>
              {ma20 && (
                <path
                  d={linePath(ma20, x, y)}
                  fill="none"
                  stroke="var(--color-chart-line)"
                  strokeWidth={1.5}
                  strokeLinejoin="round"
                />
              )}
              {ma50 && (
                <path
                  d={linePath(ma50, x, y)}
                  fill="none"
                  stroke="var(--color-chart-line)"
                  strokeWidth={1.5}
                  strokeDasharray="5 3"
                  opacity={0.7}
                />
              )}
            </g>

            {/* RSI pane */}
            {rsi && (
              <g>
                <rect
                  x={PAD.left}
                  y={rsiTop}
                  width={plotW}
                  height={RSI_H}
                  fill="none"
                  stroke="var(--color-chart-grid)"
                />
                {[30, 70].map((v) => (
                  <g key={v}>
                    <line
                      x1={PAD.left}
                      x2={PAD.left + plotW}
                      y1={yRsi(v)}
                      y2={yRsi(v)}
                      stroke="var(--color-text-muted)"
                      strokeDasharray="3 3"
                      opacity={0.6}
                    />
                    <text
                      x={width - PAD.right + 8}
                      y={yRsi(v)}
                      dominantBaseline="middle"
                      className={`num ${label}`}
                    >
                      {v}
                    </text>
                  </g>
                ))}
                <path
                  d={linePath(rsi, x, yRsi)}
                  fill="none"
                  stroke="var(--color-chart-line)"
                  strokeWidth={1.5}
                  strokeLinejoin="round"
                />
                <text x={PAD.left + 6} y={rsiTop + 12} className={label}>
                  RSI 14{hover !== null ? ` · ${f2(rsi[hover])}` : ''}
                </text>
              </g>
            )}

            {/* MACD pane */}
            {macd && hasMacd && (
              <g>
                <rect
                  x={PAD.left}
                  y={macdTop}
                  width={plotW}
                  height={MACD_H}
                  fill="none"
                  stroke="var(--color-chart-grid)"
                />
                <line
                  x1={PAD.left}
                  x2={PAD.left + plotW}
                  y1={yMacd(0)}
                  y2={yMacd(0)}
                  stroke="var(--color-text-muted)"
                  opacity={0.5}
                />
                {macd.hist.map((v, i) =>
                  v === null ? null : (
                    <rect
                      key={`h${i}`}
                      x={x(i) - bodyW / 2}
                      y={Math.min(yMacd(0), yMacd(v))}
                      width={bodyW}
                      height={Math.max(1, Math.abs(yMacd(v) - yMacd(0)))}
                      fill="var(--color-text-muted)"
                      opacity={v >= 0 ? 0.55 : 0.28}
                    />
                  ),
                )}
                <path
                  d={linePath(macd.macd, x, yMacd)}
                  fill="none"
                  stroke="var(--color-chart-line)"
                  strokeWidth={1.5}
                  strokeLinejoin="round"
                />
                <path
                  d={linePath(macd.signal, x, yMacd)}
                  fill="none"
                  stroke="var(--color-chart-line)"
                  strokeWidth={1.5}
                  strokeDasharray="5 3"
                  opacity={0.7}
                />
                <text x={PAD.left + 6} y={macdTop + 12} className={label}>
                  MACD 12, 26, 9{hover !== null ? ` · ${f2(macd.macd[hover])}` : ''}
                </text>
              </g>
            )}

            {/* time axis */}
            {xLabels.map((i, k) => (
              <text
                key={i}
                x={x(i)}
                y={height - 7}
                textAnchor={k === 0 ? 'start' : k === xLabels.length - 1 ? 'end' : 'middle'}
                className={label}
              >
                {formatDate(locale, candles[i].time, xOpts)}
              </text>
            ))}

            {onDrawingsChange && (
              <DrawingLayer
                view={drawingView}
                tools={draw}
                drawings={drawings}
                clipPath={`url(#${clipId})`}
                formatPrice={(v) => formatNumber(locale, v, 2)}
              />
            )}

            {/* crosshair; it must not take presses meant for a drawing under it */}
            {tip !== null && (
              <line
                pointerEvents="none"
                x1={x(tip)}
                x2={x(tip)}
                y1={priceTop}
                y2={lastBottom}
                stroke="var(--color-text-muted)"
                strokeDasharray="3 3"
              />
            )}
          </svg>
        )}

        {c && (
          <div
            role="status"
            className="pointer-events-none absolute top-1 z-10 w-48 rounded-lg border border-hairline bg-surface-2 px-3 py-2 text-xs shadow-lg"
            style={{ left: tipLeft }}
          >
            <p className="text-text-muted">{formatDate(locale, c.time, dateOptions)}</p>
            <dl className="num mt-1 grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5">
              <dt className="text-text-muted">O</dt>
              <dd className="text-right">{f2(c.open)}</dd>
              <dt className="text-text-muted">H</dt>
              <dd className="text-right">{f2(c.high)}</dd>
              <dt className="text-text-muted">L</dt>
              <dd className="text-right">{f2(c.low)}</dd>
              <dt className="text-text-muted">C</dt>
              <dd className="text-right font-semibold">
                {f2(c.close)}
                {prev && prev.close ? (
                  <span className="ml-1 font-normal text-text-muted">
                    {formatSigned(locale, ((c.close - prev.close) / prev.close) * 100, 2)}%
                  </span>
                ) : null}
              </dd>
              <dt className="text-text-muted">Vol</dt>
              <dd className="text-right">{formatCompact(locale, c.volume)}</dd>
              {ma20 && tip !== null && (
                <>
                  <dt className="text-text-muted">MA20</dt>
                  <dd className="text-right">{f2(ma20[tip])}</dd>
                </>
              )}
              {ma50 && tip !== null && (
                <>
                  <dt className="text-text-muted">MA50</dt>
                  <dd className="text-right">{f2(ma50[tip])}</dd>
                </>
              )}
              {bb && tip !== null && (
                <>
                  <dt className="text-text-muted">BB</dt>
                  <dd className="text-right">
                    {f2(bb.lower[tip])} – {f2(bb.upper[tip])}
                  </dd>
                </>
              )}
              {rsi && tip !== null && (
                <>
                  <dt className="text-text-muted">RSI</dt>
                  <dd className="text-right">{f2(rsi[tip])}</dd>
                </>
              )}
              {macd && tip !== null && (
                <>
                  <dt className="text-text-muted">MACD</dt>
                  <dd className="text-right">{f3(macd.macd[tip])}</dd>
                  <dt className="text-text-muted">Signal</dt>
                  <dd className="text-right">{f3(macd.signal[tip])}</dd>
                  <dt className="text-text-muted">Hist</dt>
                  <dd className="text-right">{f3(macd.hist[tip])}</dd>
                </>
              )}
              {lines?.map((l) => (
                <Fragment key={`tip${l.kind}`}>
                  <dt className="text-text-muted">{l.kind === 'support' ? 'S' : 'R'}</dt>
                  <dd className="text-right">{f2(trendAt(l, tip!))}</dd>
                </Fragment>
              ))}
            </dl>
          </div>
        )}
      </div>
      {onDrawingsChange && (
        <DrawingList
          drawings={drawings}
          selectedId={draw.selectedId}
          onSelect={draw.select}
          onDelete={(id) => {
            focusChart();
            draw.remove(id);
          }}
          onClear={() => {
            focusChart();
            draw.clear();
          }}
          describe={describe}
        />
      )}
    </div>
  );
}
