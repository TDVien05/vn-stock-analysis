import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it } from 'vitest';
import { DeltaBadge } from './delta-badge';

const renderIn = (locale: string, percent: number) =>
  render(
    <NextIntlClientProvider locale={locale} messages={{}}>
      <DeltaBadge percent={percent} />
    </NextIntlClientProvider>,
  );

describe('DeltaBadge', () => {
  it('always shows the sign and uses the price-up colour for gains', () => {
    renderIn('en', 6);
    const el = screen.getByText('+6.0%');
    expect(el.closest('span')).toHaveClass('text-price-up');
  });

  it('formats by locale and uses price-down for losses', () => {
    renderIn('vi', -4.25);
    const el = screen.getByText(/4,25/);
    expect(el.textContent).toMatch(/[-−]4,25/);
    expect(el.closest('span')).toHaveClass('text-price-down');
  });
});
