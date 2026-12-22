import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it } from 'vitest';
import en from '@/i18n/messages/en.json';
import { StreamStatusText } from './stream-status';

const renderStatus = (status: 'live' | 'connecting' | 'offline') =>
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <StreamStatusText status={status} />
    </NextIntlClientProvider>,
  );

describe('StreamStatusText', () => {
  it('shows a good-toned dot next to the word when live', () => {
    renderStatus('live');
    const label = screen.getByText(en.common.stream.live);
    expect(label.firstElementChild).toHaveClass('bg-tone-good');
  });

  it('shows a warning dot while connecting', () => {
    renderStatus('connecting');
    const label = screen.getByText(en.common.stream.connecting);
    expect(label.firstElementChild).toHaveClass('bg-warning');
  });

  it('shows a neutral dot when offline, with neither the good nor the warning colour', () => {
    renderStatus('offline');
    const label = screen.getByText(en.common.stream.offline);
    expect(label.firstElementChild).not.toHaveClass('bg-tone-good');
    expect(label.firstElementChild).not.toHaveClass('bg-warning');
  });
});
