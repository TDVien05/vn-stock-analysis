'use client';

import { useLocale } from 'next-intl';
import { cn } from '@/shared/utils/cn';

/**
 * Small change badge for KPI tiles: arrow + signed percentage (DESIGN.md B4, B13).
 * Colour is never the only signal: the sign is always shown.
 */
export function DeltaBadge({ percent, className }: { percent: number; className?: string }) {
  const locale = useLocale();
  const text = new Intl.NumberFormat(locale, {
    style: 'percent',
    signDisplay: 'exceptZero',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(percent / 100);
  const tone =
    percent > 0
      ? 'bg-price-up/10 text-price-up'
      : percent < 0
        ? 'bg-price-down/10 text-price-down'
        : 'bg-price-ref/10 text-price-ref';
  return (
    <span
      className={cn(
        'num inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 text-xs font-semibold',
        tone,
        className,
      )}
    >
      <span aria-hidden className="text-[0.7em] leading-none">
        {percent > 0 ? '▲' : percent < 0 ? '▼' : '■'}
      </span>
      {text}
    </span>
  );
}
