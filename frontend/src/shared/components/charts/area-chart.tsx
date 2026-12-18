'use client';

import { useEffect, useId, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react';
import { formatDate, formatNumber, formatSigned } from '@/shared/utils/format';
import { labelIndexes, nearestIndex, niceTicks } from './chart-math';

export interface AreaPoint {
  /** Unix seconds. */
  time: number;
  value: number;
  volume?: number;
}

const PAD = { top: 12, right: 56, bottom: 26, left: 4 };

/**
 * Area chart (DESIGN.md B8), drawn as plain SVG so it needs no charting library. A series of prices is
 * green or red by where it ends against where it starts; hover or arrow keys show a tooltip.
 */
export function AreaChart({
  data,
  height = 288,
  ariaLabel,
  locale,
  intraday,
  dateOptions,
  volumeLabel,
}: {
  data: AreaPoint[];
  height?: number;
  ariaLabel: string;
  locale: string;
  /** Points are bars within a day: the tooltip shows the time as well as the date. */
  intraday?: boolean;
  /** How a point is dated (axis and tooltip) when it stands for a month or a year. */
  dateOptions?: Intl.DateTimeFormatOptions;
  /** When set, volume is drawn as faint bars along the bottom and listed in the tooltip. */
  volumeLabel?: string;
}) {
  const wrapRef = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  const [hover, setHover] = useState<number | null>(null);
  const gradientId = useId();

  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const ro = new ResizeObserver(([entry]) => setWidth(Math.floor(entry.contentRect.width)));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const n = data.length;
  const plotW = Math.max(0, width - PAD.left - PAD.right);
  const plotH = height - PAD.top - PAD.bottom;
  const values = data.map((p) => p.value);
  const lo = n ? Math.min(...values) : 0;
  const hi = n ? Math.max(...values) : 1;
  const margin = (hi - lo || Math.abs(hi) * 0.02 || 1) * 0.08;
  const yMin = lo - margin;
  const yMax = hi + margin;
  const x = (i: number) => PAD.left + (n > 1 ? (i / (n - 1)) * plotW : plotW / 2);
  const y = (v: number) => PAD.top + (1 - (v - yMin) / (yMax - yMin)) * plotH;

  const ready = width > 0 && n > 1;
  const move = n > 1 ? data[n - 1].value - data[0].value : 0;
  const tone =
    move > 0 ? 'var(--color-price-up)' : move < 0 ? 'var(--color-price-down)' : 'var(--color-price-ref)';
  const line = ready
    ? data.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(p.value).toFixed(1)}`).join(' ')
    : '';
  const baseY = PAD.top + plotH;
  const area = ready ? `${line} L${x(n - 1).toFixed(1)} ${baseY} L${x(0).toFixed(1)} ${baseY} Z` : '';
  const ticks = ready ? niceTicks(yMin, yMax, 4) : [];
  const spanDays = n > 1 ? (data[n - 1].time - data[0].time) / 86400 : 0;
  const xLabelOpts: Intl.DateTimeFormatOptions =
    dateOptions ?? (spanDays > 200 ? { month: 'short', year: '2-digit' } : { day: 'numeric', month: 'short' });
  const xLabels = ready ? labelIndexes(n, width < 480 ? 3 : 5) : [];

  const point = hover !== null ? data[hover] : null;
  const prev = hover !== null && hover > 0 ? data[hover - 1] : null;

  const onMove = (e: PointerEvent<SVGSVGElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    setHover(nearestIndex(e.clientX - rect.left, PAD.left, plotW, n));
  };
  const onKey = (e: KeyboardEvent<SVGSVGElement>) => {
    if (e.key === 'ArrowLeft') setHover((h) => Math.max(0, (h ?? n) - 1));
    else if (e.key === 'ArrowRight') setHover((h) => Math.min(n - 1, (h ?? -1) + 1));
    else if (e.key === 'Escape') setHover(null);
    else return;
    e.preventDefault();
  };

  const maxVolume = volumeLabel ? Math.max(0, ...data.map((p) => p.volume ?? 0)) : 0;
  const barW = n > 1 ? Math.max(1, (plotW / (n - 1)) * 0.6) : 1;
  const tipTime: Intl.DateTimeFormatOptions = intraday
    ? { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }
    : (dateOptions ?? { dateStyle: 'medium' });

  const tipLeft = point ? Math.min(Math.max(x(hover!) - 88, 0), Math.max(0, width - 176)) : 0;

  return (
    <div ref={wrapRef} className="relative w-full" style={{ height }}>
      {ready && (
        <svg
          width={width}
          height={height}
          role="img"
          aria-label={ariaLabel}
          tabIndex={0}
          onPointerMove={onMove}
          onPointerLeave={() => setHover(null)}
          onKeyDown={onKey}
          onBlur={() => setHover(null)}
          className="touch-pan-y rounded-lg outline-none focus-visible:outline-2 focus-visible:outline-focus"
        >
          <defs>
            <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" style={{ stopColor: tone, stopOpacity: 0.28 }} />
              <stop offset="100%" style={{ stopColor: tone, stopOpacity: 0 }} />
            </linearGradient>
          </defs>

          {ticks.map((t) => (
            <g key={t}>
              <line
                x1={PAD.left}
                x2={width - PAD.right}
                y1={y(t)}
                y2={y(t)}
                stroke="var(--color-chart-grid)"
              />
              <text
                x={width - PAD.right + 8}
                y={y(t)}
                dominantBaseline="middle"
                className="num fill-text-muted text-[11px]"
              >
                {formatNumber(locale, t, t % 1 ? 1 : 0)}
              </text>
            </g>
          ))}
          {xLabels.map((i, k) => (
            <text
              key={i}
              x={x(i)}
              y={height - 6}
              textAnchor={k === 0 ? 'start' : k === xLabels.length - 1 ? 'end' : 'middle'}
              className="fill-text-muted text-[11px]"
            >
              {formatDate(locale, data[i].time, xLabelOpts)}
            </text>
          ))}

          {maxVolume > 0 &&
            data.map((p, i) => {
              const h = ((p.volume ?? 0) / maxVolume) * plotH * 0.22;
              const left = Math.max(PAD.left, x(i) - barW / 2);
              return (
                <rect
                  key={p.time}
                  data-volume
                  x={left}
                  y={baseY - h}
                  width={Math.max(0, Math.min(barW, width - PAD.right - left))}
                  height={h}
                  fill="var(--color-text-muted)"
                  opacity={0.25}
                />
              );
            })}

          <path d={area} fill={`url(#${gradientId})`} />
          <path d={line} fill="none" stroke={tone} strokeWidth={1.75} strokeLinejoin="round" />

          {point && hover !== null && (
            <g>
              <line
                x1={x(hover)}
                x2={x(hover)}
                y1={PAD.top}
                y2={baseY}
                stroke="var(--color-text-muted)"
                strokeDasharray="3 3"
              />
              <circle
                cx={x(hover)}
                cy={y(point.value)}
                r={4.5}
                fill="var(--color-surface)"
                stroke={tone}
                strokeWidth={2}
              />
            </g>
          )}
        </svg>
      )}

      {point && (
        <div
          role="status"
          className="pointer-events-none absolute top-1 z-10 w-44 rounded-lg border border-hairline bg-surface-2 px-3 py-2 text-xs shadow-lg"
          style={{ left: tipLeft }}
        >
          <p className="text-text-muted">{formatDate(locale, point.time, tipTime)}</p>
          <p className="num mt-0.5 text-sm font-semibold">{formatNumber(locale, point.value, 2)}</p>
          {prev && (
            <p className="num mt-0.5 text-text-muted">{formatSigned(locale, point.value - prev.value, 2)}</p>
          )}
          {volumeLabel && point.volume !== undefined && (
            <p className="num mt-0.5 text-text-muted">
              {volumeLabel}: <span className="text-text">{formatNumber(locale, point.volume)}</span>
            </p>
          )}
        </div>
      )}
    </div>
  );
}
