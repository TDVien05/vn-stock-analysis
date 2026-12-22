import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it } from 'vitest';
import en from '@/i18n/messages/en.json';
import type { Criterion, Technical } from '../types';
import { CriteriaList } from './criteria-list';
import { ReadingSections } from './reading-sections';
import { SignalList } from './signal-list';
import { TechnicalTable } from './technical-table';

function wrap(ui: React.ReactNode) {
  return render(
    <NextIntlClientProvider locale="en" messages={en}>
      {ui}
    </NextIntlClientProvider>,
  );
}

/** The grid row that holds a label in its dt; its dd elements are the value cells. */
const rowOf = (label: string) => screen.getByText(label).parentElement as HTMLElement;

const tech = {
  bars: 246,
  lastDate: '2026-12-11',
  lastClose: 47.6,
  sma20: 46.3,
  sma50: 51.09,
  sma200: 61.31,
  vsSma20: 2.8,
  vsSma50: -6.8,
  vsSma200: -22.4,
  rsi14: 50,
  macd: -0.974,
  macdSignal: -1.66,
  macdHistogram: 0.686,
  atr14Pct: 3.71,
  volumeRatio20: 0.59,
  volumeBasis: 'full',
  volumeAsOf: null,
  avgVolume20: 13922530,
  high20: 49.85,
  low20: 43.06,
  vsHigh20: -4.5,
  vsLow20: 10.5,
  high60: 66.47,
  low60: 43.06,
  vsHigh60: -28.4,
  vsLow60: 10.5,
  change20: -1.7,
  change60: 2.4,
  change120: -24.1,
  change250: null,
  adx14: 31.2,
  plusDi: 18.4,
  minusDi: 27.9,
  bbUpper: 49.1,
  bbLower: 43.5,
  bbWidthPct: 12.1,
  bbWidthRank120: 55,
  obv20Pct: 12.4,
  rangePos60: 19.4,
  drawdownMaxPct: -53.2,
  drawdownNowPct: -41.3,
  avgValue20: 812.4,
  support: null,
  resistance: null,
  vsSupport: null,
  vsResistance: null,
  vsIndex20: null,
  vsIndex60: null,
  vsIndex120: null,
  vsIndex250: null,
  signals: [
    { group: 'trend', bias: 'positive', code: 'trend_up' },
    { group: 'momentum', bias: 'neutral', code: 'momentum_mixed' },
    { group: 'volatility', bias: 'negative', code: 'squeeze' },
  ],
} as unknown as Technical;

describe('intent colours outside prices', () => {
  it('SignalList colours a bias with intent colours and never with price colours', () => {
    const { container } = wrap(<SignalList t={tech} />);
    const signals = en.insight.signals;

    const good = rowOf(signals.groups.trend).querySelectorAll('dd')[0];
    expect(good).toHaveTextContent(signals.bias.positive);
    expect(good).toHaveClass('text-tone-good');
    expect(good.querySelector('span[aria-hidden]')).toHaveTextContent('▲');

    const neutral = rowOf(signals.groups.momentum).querySelectorAll('dd')[0];
    expect(neutral).toHaveTextContent(signals.bias.neutral);
    expect(neutral).toHaveClass('text-text-muted');

    const bad = rowOf(signals.groups.volatility).querySelectorAll('dd')[0];
    expect(bad).toHaveTextContent(signals.bias.negative);
    expect(bad).toHaveClass('text-tone-bad');
    expect(bad.querySelector('span[aria-hidden]')).toHaveTextContent('▼');

    expect(container.querySelectorAll('[class*="price-"]')).toHaveLength(0);
  });

  it('CriteriaList colours each status with an intent colour and marks the checks', () => {
    const criteria = [
      {
        code: 'trend_long',
        status: 'met',
        checks: [
          {
            code: 'close_above_sma200',
            pass: true,
            values: [
              { name: 'close', value: 47.6 },
              { name: 'sma200', value: 61.31 },
            ],
          },
        ],
      },
      {
        code: 'change_long',
        status: 'partial',
        checks: [
          {
            code: 'close_above_sma200',
            pass: false,
            values: [
              { name: 'close', value: 47.6 },
              { name: 'sma200', value: 61.31 },
            ],
          },
        ],
      },
      { code: 'volatility', status: 'not_met', checks: [] },
      { code: 'liquidity', status: 'no_data', checks: [] },
    ] as unknown as Criterion[];
    const { container } = wrap(<CriteriaList style="long_term" criteria={criteria} />);
    const criteriaText = en.insight.criteria;

    const status = (name: string) =>
      rowOf(criteriaText.names[name as 'trend_long']).querySelectorAll('dd')[0];
    expect(status('trend_long')).toHaveTextContent(criteriaText.status.met);
    expect(status('trend_long')).toHaveClass('text-tone-good');
    expect(status('change_long')).toHaveClass('text-warning');
    expect(status('volatility')).toHaveClass('text-tone-bad');
    expect(status('liquidity')).toHaveClass('text-text-muted');

    expect(screen.getByText('✓')).toHaveClass('text-tone-good');
    expect(screen.getByText('✕')).toHaveClass('text-tone-bad');
    expect(container.querySelectorAll('[class*="price-"]')).toHaveLength(0);
  });

  it('TechnicalTable colours price changes with the price colours', () => {
    wrap(<TechnicalTable t={tech} />);
    expect(screen.getByText('-1.7%')).toHaveClass('text-price-down');
    expect(screen.getByText('+2.4%')).toHaveClass('text-price-up');
  });

  it.each([
    [25, 'bg-warning'],
    [50, 'bg-text'],
    [75, 'bg-warning'],
  ])('TechnicalTable marks RSI %s with %s (warning only at the extremes)', (rsi, cls) => {
    wrap(<TechnicalTable t={{ ...tech, rsi14: rsi }} />);
    // The label sits in a Term button inside the dt; the row is the nearest relative ancestor.
    const row = screen.getByText('RSI 14').closest('div.relative') as HTMLElement;
    expect(row.querySelector('span.size-2\\.5')).toHaveClass(cls);
  });

  it('ReadingSections marks the risks heading with the warning colour and leaves overview plain', () => {
    const text = [
      'Overview',
      'The close is 2.8% above SMA20.',
      'Criteria',
      '- Trend: not met.',
      'Technicals',
      '- RSI: 47.8.',
      'Risks',
      '- Volatility: 3.71% a day.',
      'Watch',
      '- SMA50 at 51.09.',
    ].join('\n');
    wrap(<ReadingSections text={text} headings={['Overview', 'Criteria', 'Technicals', 'Risks', 'Watch']} />);

    expect(screen.getByRole('heading', { name: 'Risks', level: 3 })).toHaveClass('text-warning');
    expect(screen.getByRole('heading', { name: 'Overview', level: 3 })).not.toHaveClass('text-warning');
    for (const h of screen.getAllByRole('heading')) expect(h.tagName).toBe('H3');
  });
});
