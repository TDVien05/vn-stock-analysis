import { describe, expect, it } from 'vitest';
import { captureChartPng } from './capture-svg';

// jsdom has no canvas: only the cases that end before drawing are checked here.
describe('captureChartPng', () => {
  it('returns null when there is nothing to draw, instead of throwing', async () => {
    expect(await captureChartPng(null)).toBeNull();
    const empty = document.createElement('div');
    empty.innerHTML = '<svg aria-hidden="true"></svg><svg role="img"></svg>'; // no layout in jsdom: zero size
    expect(await captureChartPng(empty)).toBeNull();
  });
});
