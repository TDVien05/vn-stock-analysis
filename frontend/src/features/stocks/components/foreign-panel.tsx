'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Term } from '@/shared/components/ui';
import { formatCompact, formatNumber, formatSigned } from '@/shared/utils/format';
import type { Stock } from '../types';

/** Foreign investors today: buy vs sell volume and the room left to buy. */
export function ForeignPanel({ foreign }: { foreign: NonNullable<Stock['foreign']> }) {
  const t = useTranslations('stocks.foreign');
  const locale = useLocale();
  const total = foreign.buyVolume + foreign.sellVolume;
  const buyPct = total ? (foreign.buyVolume / total) * 100 : 50;
  const net = foreign.buyVolume - foreign.sellVolume;
  return (
    <div className="mt-4">
      <div className="num flex items-baseline justify-between text-sm">
        <span>
          <span className="text-text-muted">{t('buy')}</span>{' '}
          <span className="font-semibold">{formatCompact(locale, foreign.buyVolume)}</span>
        </span>
        <span>
          <span className="text-text-muted">{t('sell')}</span>{' '}
          <span className="font-semibold">{formatCompact(locale, foreign.sellVolume)}</span>
        </span>
      </div>
      <div aria-hidden className="mt-2 flex h-2 gap-0.5 overflow-hidden rounded-full bg-fill">
        <span className="bg-price-up" style={{ width: `${buyPct}%` }} />
        <span className="bg-price-down" style={{ width: `${100 - buyPct}%` }} />
      </div>
      <dl className="num mt-4 space-y-1.5 text-xs">
        <div className="flex justify-between">
          <dt className="text-text-muted">
            <Term id="foreignNet">{t('net')}</Term>
          </dt>
          <dd className="font-medium">{formatSigned(locale, net, 0)}</dd>
        </div>
        {foreign.roomLimit > 0 && (
          <div className="flex justify-between">
            <dt className="text-text-muted">
              <Term id="foreignRoom">{t('roomLeft')}</Term>
            </dt>
            <dd className="font-medium" title={formatNumber(locale, foreign.buyRoomLeft)}>
              {formatCompact(locale, foreign.buyRoomLeft)}
            </dd>
          </div>
        )}
      </dl>
    </div>
  );
}
