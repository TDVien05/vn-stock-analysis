'use client';

import { X } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';
import { DeltaBadge } from '@/shared/components/data';
import { STATE_CLASS, STATE_GLYPH, basisOf, changeOf, priceState, useStock } from '@/features/stocks';
import { formatNumber } from '@/shared/utils/format';

/** Side padding of every cell but the action one; the first is flush with the card's text. */
export const cellX = 'px-1 first:pl-0 @min-[24rem]:px-2';

/** One watched symbol: price from the shared stock cache (kept fresh by the realtime stream). */
export function WatchlistRow({
  symbol,
  realtime,
  onRemove,
  removing,
}: {
  symbol: string;
  /** true: realtime; false: refreshed over REST only; undefined: not known yet. */
  realtime: boolean | undefined;
  onRemove: () => void;
  removing: boolean;
}) {
  const t = useTranslations('watchlist');
  const locale = useLocale();
  const q = useStock(symbol);
  const s = q.data;
  const state = s?.price ? priceState(s.price.last, basisOf(s)) : null;
  const change = s?.price ? changeOf(s.price.last, basisOf(s)) : null;

  return (
    <tr className="border-t border-hairline hover:bg-fill">
      <td className={`${cellX} py-2.5`}>
        <Link
          href={`/stocks/${symbol}`}
          className="font-semibold focus-visible:outline-2 focus-visible:outline-focus"
        >
          {symbol}
        </Link>
        {s?.instrument?.shortName && (
          <span className="ml-2 hidden max-w-[calc(100cqw-30rem)] truncate align-bottom font-normal text-text-muted @min-[36rem]:inline-block">
            {s.instrument.shortName}
          </span>
        )}
      </td>
      <td className={`num ${cellX} py-2.5 text-right font-medium ${state ? STATE_CLASS[state] : ''}`}>
        {s?.price ? (
          <>
            {state && <span className="mr-1 text-[0.7em]">{STATE_GLYPH[state]}</span>}
            {formatNumber(locale, s.price.last, 2)}
          </>
        ) : (
          <span className="text-text-muted">—</span>
        )}
      </td>
      <td className={`${cellX} py-2.5 text-right`}>
        {change ? <DeltaBadge percent={change.pct} /> : <span className="text-text-muted">—</span>}
      </td>
      <td className={`num ${cellX} hidden py-2.5 text-right text-text-muted @min-[26rem]:table-cell`}>
        {s?.price ? formatNumber(locale, s.price.volume) : '—'}
      </td>
      <td className={`${cellX} whitespace-nowrap py-2.5 text-right text-xs`}>
        {/* Text, not colour alone: realtime vs REST-only (the realtime budget is shared). */}
        <span className="text-text-muted">
          {realtime !== undefined && (
            <>
              <span aria-hidden className={`mr-1.5 ${realtime ? 'text-tone-good' : ''}`}>
                {realtime ? '●' : '○'}
              </span>
              {realtime ? t('realtime') : t('delayed')}
            </>
          )}
        </span>
      </td>
      <td className="w-10 py-2.5 text-right">
        <button
          type="button"
          onClick={onRemove}
          disabled={removing}
          aria-label={t('removeSymbol', { symbol })}
          className="inline-grid size-7 place-items-center rounded-md text-text-muted hover:bg-surface-2 hover:text-text focus-visible:outline-2 focus-visible:outline-focus disabled:opacity-50"
        >
          <X aria-hidden className="size-4" />
        </button>
      </td>
    </tr>
  );
}
