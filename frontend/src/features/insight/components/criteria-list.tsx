'use client';

import { useLocale, useTranslations } from 'next-intl';
import { TONE_TEXT } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { formatNumber, formatPct, formatPrice, formatSignedPct } from '../lib/format';
import type { Criterion, Style } from '../types';

const STATUS = {
  met: { mark: '●', tone: 'good' },
  partial: { mark: '◐', tone: 'warn' },
  not_met: { mark: '○', tone: 'bad' },
  no_data: { mark: '–', tone: 'muted' },
} as const;

/** The numbers a check compared, formatted by what they are; the names are the backend's CheckValue names. */
function checkValues(locale: string, values: { name: string; value: number }[]): Record<string, string> {
  const fmt = (name: string, v: number) => {
    if (name === 'close' || name.startsWith('sma')) return formatPrice(locale, v);
    if (name.startsWith('change')) return formatSignedPct(locale, v);
    if (name === 'atr14Pct') return formatPct(locale, v);
    if (name === 'macdHistogram') return formatNumber(locale, v, 3);
    return formatNumber(locale, v, 1);
  };
  return Object.fromEntries(values.map((v) => [v.name, fmt(v.name, v.value)]));
}

/**
 * How the style's main criteria grade on today's numbers, by the backend's fixed rules (no AI). The status
 * is text plus a mark in an intent colour, never a price colour.
 */
export function CriteriaList({ style, criteria }: { style: Style; criteria: Criterion[] }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const title = t('criteria.title', { style: t(`styles.${style}.label`) });
  return (
    <section className="@container" aria-label={title}>
      <h3 className="text-sm font-medium">{title}</h3>
      <dl className="mt-2 divide-y divide-hairline rounded-lg border border-hairline px-4">
        {criteria.map((c) => (
          <div
            key={c.code}
            className="grid gap-x-4 gap-y-1 py-2.5 text-sm @min-[24rem]:grid-cols-[9rem_1fr] @min-[36rem]:grid-cols-[9rem_8rem_1fr]"
          >
            <dt className="text-text-muted">{t(`criteria.names.${c.code}`)}</dt>
            <dd className={cn('font-semibold', TONE_TEXT[STATUS[c.status].tone])}>
              <span aria-hidden className="mr-1.5 text-xs">
                {STATUS[c.status].mark}
              </span>
              {t(`criteria.status.${c.status}`)}
            </dd>
            <dd className="num text-text-muted @min-[24rem]:col-span-2 @min-[36rem]:col-span-1">
              {c.checks.length === 0 ? (
                t('criteria.noData')
              ) : (
                <ul className="space-y-0.5">
                  {c.checks.map((k) => (
                    <li key={k.code}>
                      <span
                        aria-hidden
                        className={cn('mr-1.5 text-xs font-semibold', TONE_TEXT[k.pass ? 'good' : 'bad'])}
                      >
                        {k.pass ? '✓' : '✕'}
                      </span>
                      <span className="sr-only">{t(k.pass ? 'criteria.pass' : 'criteria.fail')}: </span>
                      {t(`criteria.checks.${k.code}`, checkValues(locale, k.values))}
                    </li>
                  ))}
                </ul>
              )}
            </dd>
          </div>
        ))}
      </dl>
      <p className="mt-2 text-xs text-text-muted">{t('criteria.note')}</p>
    </section>
  );
}
