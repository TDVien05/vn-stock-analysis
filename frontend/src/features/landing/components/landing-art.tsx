import { Check, Info, NotebookPen, Wallet } from 'lucide-react';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';

/*
 * Small static mocks of the app's screens, used as decoration on the landing page (aria-hidden).
 * The numbers are illustrative only; the section caption says so. The text next to each mock carries the meaning.
 */

export const tile = 'rounded-xl border border-hairline bg-surface shadow-soft';

/** Centered stage for each module illustration. */
export function Stage({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div aria-hidden className={cn('relative flex w-full items-center justify-center py-2', className)}>
      <div className="w-full">{children}</div>
    </div>
  );
}

const ROWS = [
  { symbol: 'FPT', price: '118,50', change: '+1,25%', tone: 'text-price-up', arrow: '▲' },
  { symbol: 'VNM', price: '61,20', change: '−0,80%', tone: 'text-price-down', arrow: '▼' },
  { symbol: 'HPG', price: '27,05', change: '0,00%', tone: 'text-price-ref', arrow: '■' },
  { symbol: 'MWG', price: '66,90', change: '+6,98%', tone: 'text-price-ceil', arrow: '▲' },
];

/** Price-board rows with the usual price colours, always with a sign or arrow. */
export function PriceBoardArt() {
  return (
    <Stage>
      <div className={cn(tile, 'mx-auto max-w-sm overflow-hidden')}>
        {ROWS.map((row) => (
          <div
            key={row.symbol}
            className="num flex items-center gap-3 border-b border-hairline px-4 py-3 text-[13px] last:border-b-0"
          >
            <span className="w-12 font-semibold text-text">{row.symbol}</span>
            <span className={cn('ml-auto font-medium', row.tone)}>{row.price}</span>
            <span className={cn('w-20 text-right', row.tone)}>
              <span className="mr-1 text-[9px]">{row.arrow}</span>
              {row.change}
            </span>
          </div>
        ))}
      </div>
    </Stage>
  );
}

// Fixed candles: [open, close, high, low] in chart units (0 = top).
const CANDLES: Array<[number, number, number, number]> = [
  [70, 60, 55, 76],
  [60, 64, 54, 70],
  [64, 52, 48, 68],
  [52, 44, 40, 56],
  [44, 50, 38, 54],
  [50, 40, 34, 52],
  [40, 46, 36, 50],
  [46, 34, 30, 48],
  [34, 28, 22, 38],
  [28, 36, 24, 40],
  [36, 26, 20, 38],
  [26, 20, 14, 30],
];

/** A candlestick chart with a moving-average line. */
export function CandleArt() {
  const step = 20;
  const ma = CANDLES.map(([o, c], i) => `${i === 0 ? 'M' : 'L'}${i * step + 14},${(o + c) / 2 + 4}`).join(
    ' ',
  );
  return (
    <Stage>
      <div className={cn(tile, 'mx-auto max-w-sm p-4')}>
        <svg viewBox="0 0 250 90" className="h-36 w-full">
          {[20, 45, 70].map((y) => (
            <line key={y} x1="0" x2="250" y1={y} y2={y} stroke="var(--color-chart-grid)" />
          ))}
          {CANDLES.map(([o, c, h, l], i) => {
            const x = i * step + 14;
            const up = c < o;
            const color = up ? 'var(--color-price-up)' : 'var(--color-price-down)';
            return (
              <g key={i}>
                <line x1={x} x2={x} y1={h} y2={l} stroke={color} strokeWidth="1.2" />
                <rect
                  x={x - 5}
                  y={Math.min(o, c)}
                  width="10"
                  height={Math.max(Math.abs(o - c), 1.5)}
                  rx="1.5"
                  fill={color}
                />
              </g>
            );
          })}
          <path
            d={ma}
            fill="none"
            stroke="var(--color-chart-line)"
            strokeWidth="1.5"
            strokeLinecap="round"
            opacity="0.75"
          />
        </svg>
        <div className="mt-2 flex gap-3 font-mono text-[10.5px] text-text-muted">
          <span>MA20</span>
          <span>RSI 14</span>
          <span>MACD</span>
          <span>Bollinger</span>
        </div>
      </div>
    </Stage>
  );
}

/** Style analysis: criteria rows with neutral checks and the fixed AI disclaimer. */
export function AnalysisArt() {
  const t = useTranslations('landing.art');
  const criteria = [
    { label: t('criterion1'), met: true },
    { label: t('criterion2'), met: true },
    { label: t('criterion3'), met: false },
  ];
  return (
    <Stage>
      <div className={cn(tile, 'mx-auto max-w-sm overflow-hidden')}>
        <div className="flex items-center justify-between gap-3 border-b border-hairline px-4 py-3">
          <span className="text-[13px] font-semibold text-text">FPT</span>
          <span className="font-mono text-[11px] text-text-muted">{t('styleLongTerm')}</span>
        </div>
        {criteria.map((item) => (
          <div key={item.label} className="flex items-center gap-3 px-4 py-2.5 text-[12.5px]">
            <span
              className={cn(
                'flex size-5 shrink-0 items-center justify-center rounded-full',
                item.met ? 'bg-primary text-primary-text' : 'border border-hairline text-text-muted',
              )}
            >
              {item.met ? <Check className="size-3" /> : <span className="text-[10px]">–</span>}
            </span>
            <span className={item.met ? 'text-text' : 'text-text-muted'}>{item.label}</span>
          </div>
        ))}
        <p className="flex items-center gap-1.5 border-t border-hairline bg-surface-2 px-4 py-2 text-[11px] text-text-muted">
          <Info className="size-3 shrink-0" /> {t('disclaimer')}
        </p>
      </div>
    </Stage>
  );
}

const MONTHS = [12, -6, 18, 9, -10, 22, 15];

/** Trading journal: monthly P/L bars (signed, price colours) and a virtual-cash note. */
export function JournalArt() {
  const t = useTranslations('landing.art');
  return (
    <Stage>
      <div className="relative mx-auto max-w-sm pt-4">
        <div className={cn(tile, 'p-4')}>
          <div className="flex items-center gap-2 text-[12.5px] font-medium text-text">
            <NotebookPen className="size-4 text-text-muted" /> {t('journal')}
          </div>
          <div className="mt-3 flex h-24 items-center gap-2.5 border-y border-hairline">
            {MONTHS.map((v, i) => (
              <div key={i} className="flex h-full flex-1 flex-col justify-center">
                <div className="flex h-1/2 items-end">
                  {v > 0 && (
                    <div
                      className="w-full rounded-t-sm bg-price-up"
                      style={{ height: `${(v / 22) * 100}%` }}
                    />
                  )}
                </div>
                <div className="flex h-1/2 items-start">
                  {v < 0 && (
                    <div
                      className="w-full rounded-b-sm bg-price-down"
                      style={{ height: `${(-v / 22) * 100}%` }}
                    />
                  )}
                </div>
              </div>
            ))}
          </div>
          <div className="num mt-3 grid grid-cols-2 gap-3 text-[12px]">
            <span className="text-text-muted">
              {t('winRate')} <span className="font-semibold text-text">62%</span>
            </span>
            <span className="text-right text-text-muted">
              {t('trades')} <span className="font-semibold text-text">48</span>
            </span>
          </div>
        </div>
        <div
          className={cn(
            tile,
            'absolute top-0 right-3 flex items-center gap-2 px-3 py-1.5 text-[11px] font-medium text-text',
          )}
        >
          <Wallet className="size-3.5 text-text-muted" /> {t('paperCash')}
        </div>
      </div>
    </Stage>
  );
}
