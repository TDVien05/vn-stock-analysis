'use client';

import { useLocale, useTranslations } from 'next-intl';
import { formatNumber, formatPct, formatSignedPct } from '../lib/format';
import type { Technical } from '../types';

const MARK = { positive: '▲', neutral: '■', negative: '▼' } as const;

/**
 * The backend's reading of each group by fixed rules, with the numbers behind it. Colour stays neutral:
 * the price colours are for prices only, and a bias is not a price change.
 */
export function SignalList({ t: x }: { t: Technical }) {
  const t = useTranslations('insight.signals');
  const locale = useLocale();
  const values = {
    adx: formatNumber(locale, x.adx14, 1),
    rsi: formatNumber(locale, x.rsi14, 1),
    hist: formatNumber(locale, x.macdHistogram, 3),
    net: formatSignedPct(locale, x.obv20Pct),
    pos: formatPct(locale, x.rangePos60),
    rank: formatPct(locale, x.bbWidthRank120),
  };
  return (
    <section aria-label={t('title')}>
      <h3 className="text-sm font-medium">{t('title')}</h3>
      <dl className="mt-2 divide-y divide-hairline rounded-lg border border-hairline px-4">
        {x.signals.map((s) => (
          <div key={s.group} className="grid gap-x-4 gap-y-1 py-2.5 text-sm sm:grid-cols-[7rem_7rem_1fr]">
            <dt className="text-text-muted">{t(`groups.${s.group}`)}</dt>
            <dd className="font-semibold">
              {s.bias ? (
                <>
                  <span aria-hidden className="mr-1.5 text-xs">
                    {MARK[s.bias]}
                  </span>
                  {t(`bias.${s.bias}`)}
                </>
              ) : (
                <span className="font-normal text-text-muted">
                  {t(s.code === 'no_data' ? 'bias.noData' : 'bias.none')}
                </span>
              )}
            </dd>
            <dd className="num text-text-muted">{t(`codes.${s.code}`, values)}</dd>
          </div>
        ))}
      </dl>
      <p className="mt-2 text-xs text-text-muted">{t('note')}</p>
    </section>
  );
}
