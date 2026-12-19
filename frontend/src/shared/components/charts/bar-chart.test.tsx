import { render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { BarChart } from './bar-chart';

// jsdom has no layout: report a fixed width.
beforeEach(() => {
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(private cb: (e: { contentRect: { width: number } }[]) => void) {}
      observe() {
        this.cb([{ contentRect: { width: 600 } }]);
      }
      disconnect() {}
    },
  );
});
afterEach(() => vi.unstubAllGlobals());

describe('BarChart', () => {
  it('keeps the value of the deepest loss clear of the month names', () => {
    for (const values of [[-4_000_000], [1_500_000, -2_000_000]]) {
      const { unmount } = render(
        <BarChart
          signed
          locale="en"
          ariaLabel="chart"
          series={[{ key: 'pnl', label: 'P/L' }]}
          groups={values.map((v, i) => ({ label: `0${i + 1}/26`, values: [v] }))}
          format={(v) => `v${v}`}
        />,
      );
      const loss = values[values.length - 1];
      const y = (text: string) =>
        Math.max(...screen.getAllByText(text, { selector: 'text' }).map((el) => Number(el.getAttribute('y'))));
      // Baselines at least one 11px line apart.
      expect(y('01/26') - y(`v${loss}`)).toBeGreaterThanOrEqual(11);
      unmount();
    }
  });
});
