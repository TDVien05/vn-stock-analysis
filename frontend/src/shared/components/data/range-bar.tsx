/** Where the current value sits between the day's low and high. */
export function RangeBar({ low, high, value }: { low: number; high: number; value: number }) {
  const pct = high > low ? Math.min(100, Math.max(0, ((value - low) / (high - low)) * 100)) : 50;
  return (
    <div aria-hidden className="relative h-1.5 w-full rounded-full bg-fill">
      <span
        className="absolute top-1/2 size-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-surface bg-text"
        style={{ left: `${pct}%` }}
      />
    </div>
  );
}
