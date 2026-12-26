import { act, fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import vn from '@/i18n/messages/vi.json';
import { Term } from './term';

function renderTerm() {
  return render(
    <NextIntlClientProvider locale="en" messages={en}>
      <Term id="rsi">RSI</Term>
    </NextIntlClientProvider>,
  );
}

const link = () => screen.getByRole('link', { name: 'RSI' });

afterEach(() => vi.useRealTimers());

describe('Term', () => {
  it('links to its entry on the glossary page, in a named tab', () => {
    renderTerm();
    expect(link().getAttribute('href')).toMatch(/\/glossary#rsi$/);
    expect(link()).toHaveAttribute('target', 'glossary');
  });

  it('shows no pop-up on focus or hover', () => {
    vi.useFakeTimers();
    renderTerm();
    act(() => link().focus());
    fireEvent.pointerEnter(link());
    act(() => void vi.advanceTimersByTime(1000));
    expect(screen.queryByRole('tooltip')).not.toBeInTheDocument();
  });

  it('has the same glossary entries and fields in both languages', () => {
    const shape = (g: Record<string, object>) =>
      Object.entries(g).map(([k, v]) => `${k}:${Object.keys(v).join(',')}`);
    expect(shape(vn.glossary)).toEqual(shape(en.glossary));
  });
});
