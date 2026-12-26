'use client';

import { useLocale, useTranslations } from 'next-intl';
import { formatNumber } from '@/shared/utils/format';
import { STATE_CLASS, STATE_GLYPH, priceState } from '../lib/price-state';
import type { Limits, Quote } from '../types';

type Level = Quote['bids'][number];

function Side({
  title,
  levels,
  max,
  limits,
  tone,
  align,
}: {
  title: string;
  levels: Level[];
  max: number;
  limits: Limits | null;
  tone: 'bg-price-up' | 'bg-price-down';
  align: 'left' | 'right';
}) {
  const locale = useLocale();
  return (
    // Beside the other side only while both fit whole numbers: never narrower than the longest row.
    <div className="min-w-full flex-1 @min-[18.5rem]:min-w-max">
      <p
        className={`mb-2 text-xs font-medium text-text-muted ${align === 'right' ? '@min-[18.5rem]:text-right' : ''}`}
      >
        {title}
      </p>
      <ul className="space-y-1">
        {levels.map((l, i) => {
          const state = priceState(l.price, limits);
          return (
            <li
              key={`${l.price}-${i}`}
              className="relative flex h-7 items-center justify-between gap-2 overflow-hidden rounded-md px-2 text-sm"
            >
              <span
                aria-hidden
                className={`absolute inset-y-0 ${align === 'right' ? 'right-0 @min-[18.5rem]:right-auto @min-[18.5rem]:left-0' : 'right-0'} ${tone} opacity-10`}
                style={{ width: `${max ? (l.quantity / max) * 100 : 0}%` }}
              />
              <span className={`num relative font-medium ${state ? STATE_CLASS[state] : ''}`}>
                {state && (
                  <span aria-hidden className="mr-1 text-[0.7em]">
                    {STATE_GLYPH[state]}
                  </span>
                )}
                {formatNumber(locale, l.price, 2)}
              </span>
              <span className="num relative text-text-muted">{formatNumber(locale, l.quantity)}</span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

/** Best bid / offer levels with a bar per level, sized by quantity. */
export function OrderBook({ quote, limits }: { quote: Quote; limits: Limits | null }) {
  const t = useTranslations('stocks.book');
  const locale = useLocale();
  const max = Math.max(1, ...quote.bids.map((l) => l.quantity), ...quote.offers.map((l) => l.quantity));
  return (
    <div className="@container">
      <div className="flex flex-wrap gap-4">
        <Side
          title={t('bid')}
          levels={quote.bids}
          max={max}
          limits={limits}
          tone="bg-price-up"
          align="left"
        />
        <Side
          title={t('offer')}
          levels={quote.offers}
          max={max}
          limits={limits}
          tone="bg-price-down"
          align="right"
        />
      </div>
      {(quote.totalBid > 0 || quote.totalOffer > 0) && (
        <p className="num mt-3 flex flex-wrap justify-between gap-x-4 gap-y-1 border-t border-hairline pt-3 text-xs text-text-muted">
          <span>
            {t('totalBid')} {formatNumber(locale, quote.totalBid)}
          </span>
          <span>
            {t('totalOffer')} {formatNumber(locale, quote.totalOffer)}
          </span>
        </p>
      )}
    </div>
  );
}
