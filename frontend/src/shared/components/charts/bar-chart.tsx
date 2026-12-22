'use client';

import { useEffect, useRef, useState } from 'react';
import { formatCompact } from '@/shared/utils/format';
import { niceTicks } from './chart-math';

export interface BarSeries {
  key: string;
  label: string;
}

export interface BarGroup {
  label: string;
  /** One value per series, in series order; null when there is no figure. */
  values: (number | null)[];
}

const PAD = { top: 18, right: 72, left: 4, axis: 22 };
/** Room under the lowest negative bar for its value, so it never runs into the group names. */
const NEGATIVE_LABEL = 14;
/** Rough width of one character of a value label (10px text). */
const LABEL_CHAR = 5.6;
// Statistics, not prices, so no price colours: the accent and the muted grey-blue.
const TONES = ['var(--color-chart-line)', 'var(--color-text-muted)'];
const OPACITY = [0.9, 0.5];

/**
 * Grouped bar chart as plain SVG (DESIGN.md B8), for statement figures by period. Negative values (a
 * loss) go below the zero line. Each bar carries its value when
 * there is room for it beside its neighbours; otherwise the axis and the bar's title give it.
 */
export function BarChart({
  groups,
  series,
  locale,
  ariaLabel,
  height = 200,
  format = (v: number) => formatCompact(locale, v),
  signed = false,
}: {
  groups: BarGroup[];
  series: BarSeries[];
  locale: string;
  ariaLabel: string;
  height?: number;
  format?: (v: number) => string;
  /** Profit and loss: colour each bar by its sign (the labels carry the sign too). */
  signed?: boolean;
}) {
  const wrapRef = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);

  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const ro = new ResizeObserver(([entry]) => setWidth(Math.floor(entry.contentRect.width)));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const all = groups.flatMap((g) => g.values).filter((v): v is number => v !== null && Number.isFinite(v));
  const lo = Math.min(0, ...all);
  const hi = Math.max(0, ...all);
  const ticks = all.length ? niceTicks(lo, hi === lo ? lo + 1 : hi, 4) : [];
  const yMin = Math.min(lo, ticks[0] ?? lo);
  const yMax = Math.max(hi, ticks[ticks.length - 1] ?? hi);
  const plotW = Math.max(0, width - PAD.left - PAD.right);
  const plotH = height - PAD.top - PAD.axis - (lo < 0 ? NEGATIVE_LABEL : 0);
  const y = (v: number) => PAD.top + (yMax === yMin ? plotH : ((yMax - v) / (yMax - yMin)) * plotH);
  const groupW = groups.length ? plotW / groups.length : 0;
  const barW = Math.min(36, (groupW * 0.7) / Math.max(1, series.length));
  const ready = width > 0 && all.length > 0;

  return (
    <div>
      <div ref={wrapRef} className="w-full" style={{ height }}>
        {ready && (
          <svg width={width} height={height} role="img" aria-label={ariaLabel}>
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
                  {format(t)}
                </text>
              </g>
            ))}
            <line
              x1={PAD.left}
              x2={width - PAD.right}
              y1={y(0)}
              y2={y(0)}
              stroke="var(--color-text-muted)"
              strokeOpacity={0.4}
            />
            {groups.map((g, gi) => {
              const cx = PAD.left + groupW * gi + groupW / 2;
              const start = cx - (barW * series.length) / 2;
              return (
                <g key={g.label}>
                  {g.values.map((v, si) => {
                    if (v === null || !Number.isFinite(v)) return null;
                    const x = start + si * barW + 1;
                    const top = Math.min(y(v), y(0));
                    const h = Math.max(1, Math.abs(y(v) - y(0)));
                    return (
                      <g key={series[si]?.key ?? si}>
                        <rect
                          x={x}
                          y={top}
                          width={barW - 2}
                          height={h}
                          rx={2}
                          fill={
                            signed ? `var(--color-price-${v < 0 ? 'down' : 'up'})` : TONES[si % TONES.length]
                          }
                          fillOpacity={OPACITY[si % OPACITY.length]}
                        >
                          <title>{`${series[si]?.label ?? ''} ${g.label}: ${format(v)}`}</title>
                        </rect>
                        {format(v).length * LABEL_CHAR <= groupW / series.length && (
                          <text
                            x={x + (barW - 2) / 2}
                            y={v >= 0 ? top - 4 : top + h + 11}
                            textAnchor="middle"
                            className="num fill-text-muted text-[10px]"
                          >
                            {format(v)}
                          </text>
                        )}
                      </g>
                    );
                  })}
                  <text x={cx} y={height - 6} textAnchor="middle" className="num fill-text-muted text-[11px]">
                    {g.label}
                  </text>
                </g>
              );
            })}
          </svg>
        )}
      </div>
      {series.length > 1 && (
        <ul className="mt-2 flex flex-wrap gap-4 text-xs text-text-muted">
          {series.map((s, i) => (
            <li key={s.key} className="inline-flex items-center gap-1.5">
              <span
                aria-hidden
                className="inline-block size-2.5 rounded-[2px]"
                style={{ background: TONES[i % TONES.length], opacity: OPACITY[i % OPACITY.length] }}
              />
              {s.label}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
