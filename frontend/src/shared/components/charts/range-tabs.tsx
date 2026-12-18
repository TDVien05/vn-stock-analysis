import { Segmented } from '@/shared/components/ui';

export const RANGES = { '1M': 22, '3M': 66, '6M': 132, '1Y': Infinity } as const;
export type RangeKey = keyof typeof RANGES;

/** Segmented control for the chart's time range (sessions, since candles are daily). */
export function RangeTabs<K extends string = RangeKey>({
  value,
  onChange,
  label,
  options = Object.keys(RANGES) as K[],
}: {
  value: K;
  onChange: (r: K) => void;
  label: string;
  /** Range keys to offer; defaults to the daily ranges of RANGES. */
  options?: readonly K[];
}) {
  return (
    <Segmented
      label={label}
      value={value}
      onChange={onChange}
      options={options.map((r) => ({ value: r, label: r }))}
    />
  );
}
