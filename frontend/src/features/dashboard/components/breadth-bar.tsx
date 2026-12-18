import { cn } from '@/shared/utils/cn';

/** Share of rising / unchanged / falling symbols as one stacked bar. */
export function BreadthBar({ up, unchanged, down }: { up: number; unchanged: number; down: number }) {
  const total = up + unchanged + down;
  const seg = (n: number) => (total ? (n / total) * 100 : 0);
  return (
    <div aria-hidden className="flex h-2 w-full gap-0.5 overflow-hidden rounded-full bg-fill">
      <span className={cn('bg-price-up')} style={{ width: `${seg(up)}%` }} />
      <span className={cn('bg-price-ref')} style={{ width: `${seg(unchanged)}%` }} />
      <span className={cn('bg-price-down')} style={{ width: `${seg(down)}%` }} />
    </div>
  );
}
