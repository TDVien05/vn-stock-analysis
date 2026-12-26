'use client';

import { useLocale } from 'next-intl';
import { FIB_RATIOS, type DrawingKind } from './drawings';
import { formatNumber } from '@/shared/utils/format';

/** A rim in the surface colour, so text stays readable over candles. */
const HALO = { stroke: 'var(--color-surface)', strokeWidth: 4, strokeLinejoin: 'round', paintOrder: 'stroke' } as const;

/**
 * Pure SVG <g> contents for one technical-analysis drawing (no event handlers).
 */
export function DrawingShape({
  kind,
  points,
  left,
  right,
  priceLabel,
  selected,
}: {
  kind: DrawingKind;
  points: { x: number; y: number }[];
  left: number;
  right: number;
  priceLabel: (y: number) => string;
  selected: boolean;
}) {
  const locale = useLocale();
  const strokeWidth = selected ? 2.5 : 1.75;
  const fillOpacity = selected ? 0.1 : 0.06;

  return (
    <g>
      {kind === 'trend' && points.length >= 2 && (
        <>
          <line
            x1={points[0].x}
            y1={points[0].y}
            x2={points[1].x}
            y2={points[1].y}
            stroke="var(--color-text)"
            strokeWidth={strokeWidth}
          />
          <line
            x1={points[0].x}
            y1={points[0].y}
            x2={points[1].x}
            y2={points[1].y}
            stroke="transparent"
            strokeWidth={14}
          />
        </>
      )}

      {kind === 'level' && points.length >= 1 && (
        <>
          <line
            x1={left}
            y1={points[0].y}
            x2={right}
            y2={points[0].y}
            stroke="var(--color-text)"
            strokeWidth={strokeWidth}
          />
          <line
            x1={left}
            y1={points[0].y}
            x2={right}
            y2={points[0].y}
            stroke="transparent"
            strokeWidth={14}
          />
          <text
            x={right - 6}
            y={points[0].y - 5}
            textAnchor="end"
            pointerEvents="none"
            {...HALO}
            className="num fill-text text-[11px]"
          >
            {priceLabel(points[0].y)}
          </text>
        </>
      )}

      {kind === 'channel' && points.length >= 2 && (() => {
        const [p1, p2, p3] = points;
        const dy = p3 ? p3.y - p1.y : null;
        const poly =
          dy !== null
            ? `${p1.x},${p1.y} ${p2.x},${p2.y} ${p2.x},${p2.y + dy} ${p1.x},${p1.y + dy}`
            : null;
        return (
          <>
            {poly && (
              <>
                <polygon
                  points={poly}
                  fill="var(--color-text)"
                  fillOpacity={fillOpacity}
                  pointerEvents="none"
                />
                {/* the inside grabs only once selected, so the chart under it can still be dragged */}
                <polygon points={poly} fill={selected ? 'transparent' : 'none'} />
              </>
            )}
            <line
              x1={p1.x}
              y1={p1.y}
              x2={p2.x}
              y2={p2.y}
              stroke="var(--color-text)"
              strokeWidth={strokeWidth}
            />
            <line
              x1={p1.x}
              y1={p1.y}
              x2={p2.x}
              y2={p2.y}
              stroke="transparent"
              strokeWidth={14}
            />
            {dy !== null && (
              <>
                <line
                  x1={p1.x}
                  y1={p1.y + dy}
                  x2={p2.x}
                  y2={p2.y + dy}
                  stroke="var(--color-text)"
                  strokeWidth={strokeWidth}
                />
                <line
                  x1={p1.x}
                  y1={p1.y + dy}
                  x2={p2.x}
                  y2={p2.y + dy}
                  stroke="transparent"
                  strokeWidth={14}
                />
              </>
            )}
          </>
        );
      })()}

      {kind === 'box' && points.length >= 2 && (() => {
        const x = Math.min(points[0].x, points[1].x);
        const y = Math.min(points[0].y, points[1].y);
        const w = Math.abs(points[1].x - points[0].x);
        const h = Math.abs(points[1].y - points[0].y);
        return (
          <>
            <rect
              x={x}
              y={y}
              width={w}
              height={h}
              fill="var(--color-text)"
              fillOpacity={fillOpacity}
              stroke="var(--color-text)"
              strokeWidth={strokeWidth}
              pointerEvents="none"
            />
            <rect
              x={x}
              y={y}
              width={w}
              height={h}
              fill={selected ? 'transparent' : 'none'}
              stroke="transparent"
              strokeWidth={14}
            />
          </>
        );
      })()}

      {kind === 'fib' && points.length >= 2 && (() => {
        const [p1, p2] = points;
        const x1 = Math.min(p1.x, p2.x);
        const x2 = Math.max(p1.x, p2.x);
        const nearRight = right - x1 < 96;
        const textX = nearRight ? x2 - 4 : x1 + 4;
        const anchor = nearRight ? 'end' : 'start';
        return FIB_RATIOS.map((ratio) => {
          const y = p2.y + ratio * (p1.y - p2.y);
          const pct = ratio * 100;
          const pctStr = formatNumber(locale, pct, Number.isInteger(pct) ? 0 : 1);
          return (
            <g key={ratio}>
              <line
                x1={x1}
                y1={y}
                x2={x2}
                y2={y}
                stroke="var(--color-text)"
                strokeOpacity={ratio === 0 || ratio === 1 ? 1 : 0.7}
                strokeWidth={strokeWidth}
              />
              <line x1={x1} y1={y} x2={x2} y2={y} stroke="transparent" strokeWidth={14} />
              <text
                x={textX}
                y={y - 4}
                textAnchor={anchor}
                pointerEvents="none"
                {...HALO}
            className="num fill-text text-[11px]"
              >
                {`${pctStr}% · ${priceLabel(y)}`}
              </text>
            </g>
          );
        });
      })()}

      {selected &&
        points.map((p, index) => (
          <g key={index}>
            <circle
              cx={p.x}
              cy={p.y}
              r={5}
              fill="var(--color-surface)"
              stroke="var(--color-text)"
              strokeWidth={1.75}
              data-handle={index}
            />
            <circle cx={p.x} cy={p.y} r={14} fill="transparent" data-handle={index} />
          </g>
        ))}
    </g>
  );
}
