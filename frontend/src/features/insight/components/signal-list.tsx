'use client';

import { useLocale, useTranslations } from 'next-intl';
import { TONE_TEXT } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { formatNumber, formatPct, formatSignedPct } from '../lib/format';
import type { Technical } from '../types';

const BIAS = {
  positive: { mark: '▲', tone: 'good' },
  neutral: { mark: '■', tone: 'muted' },
  negative: { mark: '▼', tone: 'bad' },
} as const;

/**
 * The backend's reading of each group by fixed rules, with the numbers behind it. Colours are
 * the intent ones, not the price ones: a bias is not a price change and must not look like a trade signal.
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
    <section className="@container" aria-label={t('title')}>
      <h3 className="text-sm font-medium">{t('title')}</h3>
      <dl className="mt-2 divide-y divide-hairline rounded-lg border border-hairline px-4">
        {x.signals.map((s) => (
          <div
            key={s.group}
            className="grid gap-x-4 gap-y-1 py-2.5 text-sm @min-[24rem]:grid-cols-[7rem_1fr] @min-[34rem]:grid-cols-[7rem_7rem_1fr]"
          >
            <dt className="text-text-muted">{t(`groups.${s.group}`)}</dt>
            <dd className={cn('font-semibold', s.bias && TONE_TEXT[BIAS[s.bias].tone])}>
              {s.bias ? (
                <>
                  <span aria-hidden className="mr-1.5 text-xs">
                    {BIAS[s.bias].mark}
                  </span>
                  {t(`bias.${s.bias}`)}
                </>
              ) : (
                <span className="font-normal text-text-muted">
                  {t(s.code === 'no_data' ? 'bias.noData' : 'bias.none')}
                </span>
              )}
            </dd>
            <dd className="num text-text-muted @min-[24rem]:col-span-2 @min-[34rem]:col-span-1">
              {t(`codes.${s.code}`, values)}
            </dd>
          </div>
        ))}
      </dl>
      <p className="mt-2 text-xs text-text-muted">{t('note')}</p>
    </section>
  );
}
