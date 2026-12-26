'use client';

import { useLocale, useTranslations } from 'next-intl';
import { memo, useState, type ReactNode } from 'react';
import { Link } from '@/i18n/navigation';
import { DeltaBadge } from '@/shared/components/data';
import { Term } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { formatCompact, formatDate, formatNumber } from '@/shared/utils/format';
import { nextSort } from '../lib/board';
import { STATE_CLASS, STATE_GLYPH, priceState } from '../lib/price-state';
import type { BoardRow, Sort, SortKey } from '../types';

/**
 * Columns by the width of the table's own frame, so the company name keeps about 10rem: first beside the
 * symbol, narrower under it, then gone. Ceiling, reference and floor go first, then market cap, then value.
 */
const SHOW = {
  live: {
    levels: '@min-[42rem]:table-cell',
    volume: '@min-[24rem]:table-cell',
    name: '@min-[27rem]:block',
    beside: '@min-[42rem]:flex-row @min-[42rem]:gap-2',
  },
  endOfDay: {
    levels: '@min-[58rem]:table-cell',
    volume: '@min-[26rem]:table-cell',
    name: '@min-[38rem]:block',
    beside: '@min-[58rem]:flex-row @min-[58rem]:gap-2',
  },
};
const SHOW_CAP = '@min-[43rem]:table-cell';
const SHOW_VALUE = '@min-[32rem]:table-cell';

/** The match price; its background flashes when it changes (CSS only, DESIGN.md B5). */
function PriceCell({
  value,
  className,
  children,
}: {
  value: number | null;
  className: string;
  children: ReactNode;
}) {
  const [seen, setSeen] = useState({ value, n: 0, flash: '' });
  if (seen.value !== value) {
    const flash = seen.value === null || value === null ? '' : value > seen.value ? 'flash-up' : 'flash-down';
    setSeen({ value, n: seen.n + 1, flash });
  }
  return (
    <td className="px-2 py-2 text-right">
      {/* A new key restarts the animation when two moves go the same way. */}
      <span key={seen.n} className={cn('num inline-block rounded px-1 font-medium', className, seen.flash)}>
        {children}
      </span>
    </td>
  );
}

const Row = memo(
  function Row({ row: r, endOfDay }: { row: BoardRow; endOfDay: boolean }) {
    const locale = useLocale();
    const show = SHOW[endOfDay ? 'endOfDay' : 'live'];
    const state =
      r.price !== null && r.reference !== null
        ? priceState(r.price, {
            reference: r.reference,
            ceiling: r.ceiling ?? 0,
            floor: r.floor ?? 0,
            status: '',
            time: '',
          })
        : null;
    const tone = state ? STATE_CLASS[state] : '';
    const level = (v: number | null, color: string) => (
      <td
        className={cn(
          'num hidden px-2 py-2 text-right',
          show.levels,
          v === null ? 'text-text-muted' : color,
        )}
      >
        {v === null ? '—' : formatNumber(locale, v, 2)}
      </td>
    );
    return (
      <tr className="border-t border-hairline transition-colors hover:bg-fill/60">
        <td className="max-w-0 py-2 pl-3 pr-2">
          <Link
            href={`/stocks/${r.symbol}`}
            className={cn(
              'flex flex-col items-baseline focus-visible:outline-2 focus-visible:outline-focus',
              show.beside,
            )}
          >
            <span className={cn('font-bold', tone)}>{r.symbol}</span>
            <span className={cn('hidden max-w-full truncate text-xs text-text-muted', show.name)}>{r.name}</span>
          </Link>
        </td>
        {level(r.ceiling, 'text-price-ceil')}
        {level(r.reference, 'text-price-ref')}
        {level(r.floor, 'text-price-floor')}
        <PriceCell value={r.price} className={r.price === null ? 'text-text-muted' : tone}>
          {r.price === null ? (
            '—'
          ) : (
            <>
              {state && (
                <span aria-hidden className="mr-1 text-[0.7em]">
                  {STATE_GLYPH[state]}
                </span>
              )}
              {formatNumber(locale, r.price, 2)}
            </>
          )}
        </PriceCell>
        <td className="px-2 py-2 text-right">
          {r.changePct === null ? (
            <span className="text-text-muted">—</span>
          ) : (
            <DeltaBadge percent={r.changePct} />
          )}
        </td>
        <td className={cn('num hidden px-2 py-2 text-right text-text-muted', show.volume)}>
          {r.volume === null ? '—' : formatNumber(locale, r.volume)}
        </td>
        {endOfDay && (
          <>
            <td className={cn('num hidden px-2 py-2 text-right text-text-muted', SHOW_VALUE)}>
              {r.avgValue20 === null ? '—' : formatCompact(locale, r.avgValue20)}
            </td>
            <td className={cn('num hidden px-2 py-2 text-right text-text-muted', SHOW_CAP)}>
              {r.marketCap === null ? '—' : formatCompact(locale, r.marketCap)}
            </td>
            <td
              className={cn(
                'num hidden whitespace-nowrap py-2 pl-2 pr-3 text-right text-xs text-text-muted',
                show.volume,
              )}
            >
              {r.day ? formatDate(locale, `${r.day}T05:00:00Z`, { day: '2-digit', month: '2-digit' }) : '—'}
            </td>
          </>
        )}
      </tr>
    );
  },
  // Rows are rebuilt on every refresh; compare what is shown.
  (a, b) => a.endOfDay === b.endOfDay && JSON.stringify(a.row) === JSON.stringify(b.row),
);

/** Price board: ceiling, reference, floor, match price, change and volume. Headers sort. */
export function BoardTable({
  rows,
  sort,
  onSort,
  label,
  endOfDay = false,
}: {
  rows: BoardRow[];
  sort: Sort | null;
  onSort: (s: Sort) => void;
  label: string;
  /** Also show the 20-session trading value and the day the price is from. */
  endOfDay?: boolean;
}) {
  const t = useTranslations('stocks');
  const head = 'px-2 py-2 font-medium';
  const show = SHOW[endOfDay ? 'endOfDay' : 'live'];
  const sortable = (key: SortKey, text: string, className: string) => {
    const on = sort?.key === key;
    return (
      <th
        scope="col"
        className={cn(head, className)}
        aria-sort={on ? (sort.desc ? 'descending' : 'ascending') : undefined}
      >
        <button
          type="button"
          onClick={() => onSort(nextSort(sort, key))}
          className={cn(
            'rounded hover:text-text focus-visible:outline-2 focus-visible:outline-focus',
            on && 'text-text',
          )}
        >
          {text}
          <span aria-hidden className="ml-1 inline-block w-2 text-[0.8em]">
            {on ? (sort.desc ? '↓' : '↑') : ''}
          </span>
        </button>
      </th>
    );
  };
  return (
    <div className="@container mt-3">
      <table className="w-full text-sm">
        <caption className="sr-only">{label}</caption>
        <thead className="bg-surface-2 text-xs text-text-muted">
          <tr>
            {sortable('symbol', t('colSymbol'), 'w-2/5 pl-3 text-left')}
            <th scope="col" className={cn(head, 'hidden text-right', show.levels)}>
              <Term id="ceiling">{t('ceiling')}</Term>
            </th>
            <th scope="col" className={cn(head, 'hidden text-right', show.levels)}>
              <Term id="reference">{t('colReference')}</Term>
            </th>
            <th scope="col" className={cn(head, 'hidden text-right', show.levels)}>
              <Term id="floor">{t('floor')}</Term>
            </th>
            {sortable('price', t('colPrice'), 'text-right')}
            {sortable('change', t('colChange'), 'text-right')}
            {sortable('volume', t('colVolume'), cn('hidden text-right', show.volume))}
            {endOfDay && (
              <>
                {sortable('value', t('colValue'), cn('hidden text-right', SHOW_VALUE))}
                {sortable('cap', t('colCap'), cn('hidden text-right', SHOW_CAP))}
                <th scope="col" className={cn(head, 'hidden pr-3 text-right', show.volume)}>
                  {t('colDay')}
                </th>
              </>
            )}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <Row key={r.symbol} row={r} endOfDay={endOfDay} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
