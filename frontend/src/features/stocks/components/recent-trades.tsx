'use client';

import { useLocale, useTranslations } from 'next-intl';
import { SIDE_TEXT } from '@/shared/components/ui';
import { formatDate, formatNumber } from '@/shared/utils/format';
import { STATE_CLASS, STATE_GLYPH, priceState } from '../lib/price-state';
import type { Limits, Trade } from '../types';

/** Latest matches, newest first. */
export function RecentTrades({ trades, limits }: { trades: Trade[]; limits: Limits | null }) {
  const t = useTranslations('stocks.trades');
  const locale = useLocale();
  return (
    <div className="mt-3 max-h-80 overflow-y-auto">
      <table className="w-full text-sm">
        <thead className="sticky top-0 bg-surface text-xs text-text-muted">
          <tr>
            <th scope="col" className="py-2 text-left font-medium">
              {t('time')}
            </th>
            <th scope="col" className="py-2 text-right font-medium">
              {t('price')}
            </th>
            <th scope="col" className="py-2 text-right font-medium">
              {t('quantity')}
            </th>
            <th scope="col" className="w-12 py-2 text-right font-medium">
              <span className="sr-only">{t('side')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {trades.map((tr, i) => {
            const state = priceState(tr.price, limits);
            const side = tr.side && (tr.side === 'BUY' ? 'buy' : 'sell');
            return (
              <tr key={`${tr.time}-${i}`} className="border-t border-hairline">
                <td className="num py-1.5 text-text-muted">
                  {formatDate(locale, tr.time, { timeStyle: 'medium' })}
                </td>
                <td className={`num py-1.5 text-right font-medium ${state ? STATE_CLASS[state] : ''}`}>
                  {state && (
                    <span aria-hidden className="mr-1 text-[0.7em]">
                      {STATE_GLYPH[state]}
                    </span>
                  )}
                  {formatNumber(locale, tr.price, 2)}
                </td>
                <td className="num py-1.5 text-right">{formatNumber(locale, tr.quantity)}</td>
                <td className={`py-1.5 text-right text-xs ${side ? SIDE_TEXT[side] : 'text-text-muted'}`}>
                  {side ? t(side) : '—'}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
