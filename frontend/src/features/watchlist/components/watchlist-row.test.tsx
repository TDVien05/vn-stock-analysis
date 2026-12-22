import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { WatchlistRow } from './watchlist-row';

vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));
vi.mock('@/features/stocks', () => ({
  useStock: () => ({ data: undefined }),
  STATE_CLASS: {},
  STATE_GLYPH: {},
  basisOf: () => 0,
  changeOf: () => null,
  priceState: () => null,
}));

const renderRow = (realtime: boolean) =>
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <table>
        <tbody>
          <WatchlistRow symbol="FPT" realtime={realtime} onRemove={() => {}} removing={false} />
        </tbody>
      </table>
    </NextIntlClientProvider>,
  );

describe('WatchlistRow feed', () => {
  it('marks a realtime row with a filled good-toned dot and the realtime word', () => {
    renderRow(true);
    const dot = screen.getByText('●');
    expect(dot).toHaveClass('text-tone-good');
    expect(dot.parentElement).toHaveTextContent(en.watchlist.realtime);
  });

  it('marks a delayed row with an empty dot, without the good tone, and the delayed word', () => {
    renderRow(false);
    const dot = screen.getByText('○');
    expect(dot).not.toHaveClass('text-tone-good');
    expect(dot.parentElement).toHaveTextContent(en.watchlist.delayed);
  });
});
