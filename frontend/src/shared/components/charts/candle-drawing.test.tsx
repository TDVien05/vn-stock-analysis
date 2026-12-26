import { fireEvent, render, screen, within } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { CandleChart, type CandlePoint } from './candle-chart';
import type { Drawing, DrawingKind } from './drawings';

const DAY = 86_400;
const BASE = 1_700_000_000;
const candles: CandlePoint[] = Array.from({ length: 100 }, (_, i) => ({
  time: BASE + i * DAY,
  open: 10 + i,
  high: 12 + i,
  low: 9 + i,
  close: 11 + i,
  volume: 1000,
}));

// The chart opens on candles 60..99 (40 bars). With no layout in jsdom: the price pane starts at x=4 and a bar is 15px.
const X = (visible: number) => 4 + (visible + 0.5) * 15;
const Y = 100;
/** Unix time of the visible bar `visible`. */
const at = (visible: number) => BASE + (60 + visible) * DAY;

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
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** A chart that keeps its drawings in state, like the page does. */
function Harness({ initial = [], onChange }: { initial?: Drawing[]; onChange: (d: Drawing[]) => void }) {
  const [drawings, setDrawings] = useState(initial);
  return (
    <NextIntlClientProvider locale="en" messages={en}>
      <CandleChart
        candles={candles}
        indicators={{}}
        initialBars={40}
        locale="en"
        ariaLabel="chart"
        drawings={drawings}
        onDrawingsChange={(d) => {
          onChange(d);
          setDrawings(d);
        }}
      />
    </NextIntlClientProvider>
  );
}

function setup(initial: Drawing[] = []) {
  const onChange = vi.fn<(d: Drawing[]) => void>();
  const { container } = render(<Harness initial={initial} onChange={onChange} />);
  const hit = (selector: string) => {
    const el = container.querySelector(selector);
    if (!el) throw new Error(`no element ${selector}`);
    return el;
  };
  return { onChange, container, hit, svg: screen.getByRole('img', { name: 'chart' }) };
}

const ptr = { pointerId: 1, pointerType: 'mouse', isPrimary: true, button: 0 };
const down = (el: Element, x: number, y = Y) => fireEvent.pointerDown(el, { ...ptr, clientX: x, clientY: y });
const move = (el: Element, x: number, y = Y) => fireEvent.pointerMove(el, { ...ptr, clientX: x, clientY: y });
const up = (el: Element, x: number, y = Y) => fireEvent.pointerUp(el, { ...ptr, clientX: x, clientY: y });
const click = (el: Element, x: number, y = Y) => {
  down(el, x, y);
  up(el, x, y);
};

const toolButton = (kind: DrawingKind) => screen.getByRole('button', { name: en.common.chartDraw.tools[kind] });
const chooseTool = (kind: DrawingKind) => fireEvent.click(toolButton(kind));
const cover = (hit: (s: string) => Element) => hit('[data-drawing="cover"]');
const drawn = (onChange: ReturnType<typeof vi.fn<(d: Drawing[]) => void>>, call = 0) =>
  onChange.mock.calls[call][0];

/** Draws one trend line from visible bar 5 to bar 12. */
function drawTrend(hit: (s: string) => Element) {
  chooseTool('trend');
  down(cover(hit), X(5));
  move(cover(hit), X(12));
  up(cover(hit), X(12));
}

describe('CandleChart drawing tools', () => {
  it('draws a trend line with press, drag and release, then turns the tool off and selects it', () => {
    const { onChange, hit } = setup();
    chooseTool('trend');
    down(cover(hit), X(5));
    move(cover(hit), X(12));
    expect(onChange).not.toHaveBeenCalled();
    up(cover(hit), X(12));

    expect(onChange).toHaveBeenCalledTimes(1);
    const [d] = drawn(onChange);
    expect(d).toMatchObject({ kind: 'trend', points: [{ time: at(5) }, { time: at(12) }] });
    expect(toolButton('trend')).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('button', { name: /^Trend line/, pressed: true })).toBeInTheDocument();
  });

  it('draws a trend line with two presses', () => {
    const { onChange, hit } = setup();
    chooseTool('trend');
    click(cover(hit), X(3));
    click(cover(hit), X(9));
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(drawn(onChange)[0]).toMatchObject({ kind: 'trend', points: [{ time: at(3) }, { time: at(9) }] });
  });

  it('Escape cancels the draft; a second Escape turns the tool off', () => {
    const { onChange, hit, svg } = setup();
    chooseTool('trend');
    down(cover(hit), X(3));
    move(cover(hit), X(9));
    fireEvent.keyDown(svg, { key: 'Escape' });
    up(cover(hit), X(9));
    expect(onChange).not.toHaveBeenCalled();
    expect(toolButton('trend')).toHaveAttribute('aria-pressed', 'true');

    fireEvent.keyDown(svg, { key: 'Escape' });
    expect(toolButton('trend')).toHaveAttribute('aria-pressed', 'false');
  });

  it('a price level needs one press', () => {
    const { onChange, hit } = setup();
    chooseTool('level');
    click(cover(hit), X(4));
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(drawn(onChange)[0]).toMatchObject({ kind: 'level', points: [{ time: at(4) }] });
  });

  it('a channel needs a base line and one more press: three points', () => {
    const { onChange, hit } = setup();
    chooseTool('channel');
    down(cover(hit), X(2));
    move(cover(hit), X(8));
    up(cover(hit), X(8));
    expect(onChange).not.toHaveBeenCalled();

    click(cover(hit), X(8), 60);
    expect(onChange).toHaveBeenCalledTimes(1);
    const [d] = drawn(onChange);
    expect(d.kind).toBe('channel');
    expect(d.points).toHaveLength(3);
    expect(d.points[0].time).toBe(at(2));
    expect(d.points[1].time).toBe(at(8));
    expect(d.points[2].time).toBe(at(2));
  });

  it('a drag while a tool is active does not pan the chart', () => {
    const { hit, svg } = setup();
    const before = svg.textContent;
    chooseTool('trend');
    down(cover(hit), X(5));
    move(cover(hit), X(25));
    up(cover(hit), X(25));
    expect(svg.textContent).toBe(before);
  });

  it('dragging a drawing calls onDrawingsChange once, on release, and does not pan', () => {
    const { onChange, hit, svg } = setup();
    drawTrend(hit);
    const id = drawn(onChange)[0].id;
    onChange.mockClear();
    const before = svg.textContent;

    const body = hit(`[data-drawing="${id}"]`);
    down(body, X(5));
    move(body, X(7)); // two bars to the right
    expect(onChange).not.toHaveBeenCalled();
    up(body, X(7));

    expect(onChange).toHaveBeenCalledTimes(1);
    expect(drawn(onChange)).toEqual([
      expect.objectContaining({ id, points: [{ time: at(7), price: expect.any(Number) }, { time: at(14), price: expect.any(Number) }] }),
    ]);
    expect(svg.textContent).toBe(before);
  });

  it('dragging a handle changes only that point', () => {
    const { onChange, hit } = setup();
    drawTrend(hit);
    const [saved] = drawn(onChange);
    onChange.mockClear();

    const handle = hit(`[data-drawing="${saved.id}"] [data-handle="1"]`);
    down(handle, X(12), Y);
    move(handle, X(10), 150);
    up(handle, X(10), 150);

    expect(onChange).toHaveBeenCalledTimes(1);
    const [moved] = drawn(onChange);
    expect(moved.points[0]).toEqual(saved.points[0]);
    expect(moved.points[1].time).toBe(at(10));
    expect(moved.points[1].price).not.toBe(saved.points[1].price);
  });

  it('a press on a drawing without movement does not change it', () => {
    const { onChange, hit } = setup();
    drawTrend(hit);
    const id = drawn(onChange)[0].id;
    onChange.mockClear();
    const body = hit(`[data-drawing="${id}"]`);
    click(body, X(5));
    expect(onChange).not.toHaveBeenCalled();
  });

  it('a cancelled drag reverts the drawing and does not save it', () => {
    const { onChange, hit } = setup();
    drawTrend(hit);
    const id = drawn(onChange)[0].id;
    onChange.mockClear();
    const line = () => hit(`[data-drawing="${id}"] line[stroke="var(--color-text)"]`).getAttribute('x1');
    const start = line();

    const body = hit(`[data-drawing="${id}"]`);
    down(body, X(5));
    move(body, X(7));
    expect(line()).not.toBe(start);
    fireEvent.pointerCancel(body, { ...ptr, clientX: X(7), clientY: Y });

    expect(line()).toBe(start);
    expect(onChange).not.toHaveBeenCalled();
  });

  it('keyboard: choose a tool, Enter, arrows to move the marker, Enter creates the drawing', () => {
    const { onChange, svg } = setup();
    chooseTool('trend');
    fireEvent.keyDown(svg, { key: 'Enter' });
    for (let i = 0; i < 3; i++) fireEvent.keyDown(svg, { key: 'ArrowLeft' });
    fireEvent.keyDown(svg, { key: 'Enter' });

    expect(onChange).toHaveBeenCalledTimes(1);
    expect(drawn(onChange)[0]).toMatchObject({ kind: 'trend', points: [{ time: at(39) }, { time: at(36) }] });
    expect(toolButton('trend')).toHaveAttribute('aria-pressed', 'false');
  });

  it('Delete removes the selected drawing', () => {
    const { onChange, hit, svg } = setup();
    drawTrend(hit);
    onChange.mockClear();
    fireEvent.keyDown(svg, { key: 'Delete' });
    expect(onChange).toHaveBeenCalledWith([]);
  });
});

describe('CandleChart drawings list', () => {
  const list = () => within(screen.getByRole('region', { name: en.common.chartDraw.listLabel }));

  it('selects a drawing from the list and deselects it again', () => {
    const { hit } = setup();
    drawTrend(hit);
    const row = list().getByRole('button', { name: /^Trend line/ });
    expect(row).toHaveAttribute('aria-pressed', 'true');
    fireEvent.click(row);
    expect(row).toHaveAttribute('aria-pressed', 'false');
    fireEvent.click(row);
    expect(row).toHaveAttribute('aria-pressed', 'true');
  });

  it('a row delete button removes that drawing', () => {
    const { onChange, hit } = setup();
    drawTrend(hit);
    onChange.mockClear();
    const label = en.common.chartDraw.delete.replace('{name}', en.common.chartDraw.tools.trend);
    fireEvent.click(list().getByRole('button', { name: new RegExp(`^${label}`) }));
    expect(onChange).toHaveBeenCalledWith([]);
    expect(screen.queryByRole('region', { name: en.common.chartDraw.listLabel })).not.toBeInTheDocument();
  });

  it('clear all asks for confirmation before it removes anything', () => {
    const { onChange, hit } = setup();
    drawTrend(hit);
    onChange.mockClear();

    fireEvent.click(screen.getByRole('button', { name: en.common.chartDraw.clearAll }));
    expect(onChange).not.toHaveBeenCalled();
    expect(list().getByRole('button', { name: /^Trend line/ })).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: en.common.confirmDelete.confirm }));
    expect(onChange).toHaveBeenCalledWith([]);
  });

  it('shows no toolbar without onDrawingsChange', () => {
    render(
      <NextIntlClientProvider locale="en" messages={en}>
        <CandleChart candles={candles} indicators={{}} initialBars={40} locale="en" ariaLabel="chart" />
      </NextIntlClientProvider>,
    );
    expect(screen.queryByRole('group', { name: en.common.chartDraw.toolbarLabel })).not.toBeInTheDocument();
  });
});
