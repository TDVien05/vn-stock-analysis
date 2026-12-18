import { act, fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { CandleChart, type CandlePoint } from './candle-chart';

const candles: CandlePoint[] = Array.from({ length: 100 }, (_, i) => ({
  time: 1_700_000_000 + i * 86_400,
  open: 10 + i,
  high: 12 + i,
  low: 9 + i,
  close: 11 + i,
  volume: 1000,
}));

// jsdom has no layout: report a fixed width, and no page offset.
beforeEach(() => {
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(private cb: (e: { contentRect: { width: number } }[]) => void) {}
      observe() {
        this.cb([{ contentRect: { width: 660 } }]);
      }
      disconnect() {}
    },
  );
});
afterEach(() => vi.unstubAllGlobals());

function renderChart() {
  const { container } = render(
    <NextIntlClientProvider locale="en" messages={en}>
      <CandleChart candles={candles} indicators={{}} initialBars={40} locale="en" ariaLabel="chart" />
    </NextIntlClientProvider>,
  );
  // Each candle draws one wick line with a stroke in a price colour.
  const shown = () => container.querySelectorAll('line[stroke^="var(--color-price"]').length;
  return { shown, svg: screen.getByRole('img', { name: 'chart' }) };
}

const button = (name: string) => screen.getByRole('button', { name });

describe('CandleChart zoom', () => {
  it('opens on the initial range and zooms with the buttons and keys', () => {
    const { shown, svg } = renderChart();
    expect(shown()).toBe(40);
    expect(button(en.common.chartZoom.reset)).toBeDisabled();

    fireEvent.click(button(en.common.chartZoom.in));
    expect(shown()).toBe(30);
    fireEvent.click(button(en.common.chartZoom.out));
    fireEvent.click(button(en.common.chartZoom.out));
    expect(shown()).toBeGreaterThan(40);

    fireEvent.keyDown(svg, { key: '0' });
    expect(shown()).toBe(40);
    fireEvent.keyDown(svg, { key: '+' });
    expect(shown()).toBe(30);
  });

  it('zooms with the wheel without scrolling the page, and stops at both ends', () => {
    const { shown, svg } = renderChart();
    const wheel = (deltaY: number) => {
      const e = new WheelEvent('wheel', { deltaY, clientX: 300, bubbles: true, cancelable: true });
      act(() => {
        svg.dispatchEvent(e);
      });
      return e;
    };
    expect(wheel(-200).defaultPrevented).toBe(true);
    expect(shown()).toBeLessThan(40);
    for (let i = 0; i < 10; i++) wheel(-500);
    expect(shown()).toBe(10);
    for (let i = 0; i < 10; i++) wheel(500);
    expect(shown()).toBe(100);
  });

  it('drags to older candles', () => {
    const { svg } = renderChart();
    const lastLabel = () => [...svg.querySelectorAll('text')].pop()?.textContent;
    const before = lastLabel();
    fireEvent.pointerDown(svg, { pointerId: 1, pointerType: 'mouse', button: 0, clientX: 100 });
    fireEvent.pointerMove(svg, { pointerId: 1, pointerType: 'mouse', clientX: 400 });
    fireEvent.pointerUp(svg, { pointerId: 1, pointerType: 'mouse', clientX: 400 });
    expect(lastLabel()).not.toBe(before);
  });
});
