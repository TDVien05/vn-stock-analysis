import { cn } from '@/shared/utils/cn';
import { formatNumber, formatSigned } from '@/shared/utils/format';

/** Profit or loss: colour, arrow and sign together, so colour is never the only signal. */
export function Pnl({
  value,
  percent,
  locale,
}: {
  value: number | null | undefined;
  percent?: number | null;
  locale: string;
}) {
  if (value === null || value === undefined) return <span className="text-text-muted">—</span>;
  const tone = value > 0 ? 'text-price-up' : value < 0 ? 'text-price-down' : 'text-price-ref';
  const glyph = value > 0 ? '▲' : value < 0 ? '▼' : '■';
  return (
    <span className={cn('num whitespace-nowrap font-medium', tone)}>
      <span aria-hidden className="mr-1 text-[0.7em]">
        {glyph}
      </span>
      {value > 0 ? '+' : ''}
      {formatNumber(locale, value)}
      {percent !== null && percent !== undefined && (
        <span className="ml-1.5 text-[0.85em] font-normal">({formatSigned(locale, percent, 2)}%)</span>
      )}
    </span>
  );
}
