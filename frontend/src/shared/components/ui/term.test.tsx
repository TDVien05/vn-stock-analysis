import { act, fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import vn from '@/i18n/messages/vi.json';
import { Term } from './term';

function renderTerm() {
  return render(
    <NextIntlClientProvider locale="en" messages={en}>
      <div data-testid="scroller">
        <Term id="rsi">RSI</Term>
      </div>
      <p>outside</p>
    </NextIntlClientProvider>,
  );
}

const trigger = () => screen.getByRole('button', { name: 'RSI' });
const tip = () => screen.queryByRole('tooltip');

afterEach(() => vi.useRealTimers());

describe('Term', () => {
  it('opens on keyboard focus, is wired to the trigger and is portalled out of its container', () => {
    renderTerm();
    expect(tip()).not.toBeInTheDocument();
    act(() => trigger().focus());
    expect(tip()).toHaveTextContent(en.glossary.rsi.body);
    expect(tip()).toHaveTextContent(en.glossary.rsi.formula);
    expect(trigger()).toHaveAttribute('aria-describedby', tip()!.id);
    expect(screen.getByTestId('scroller')).not.toContainElement(tip());
  });

  it('closes on Escape and on a tap elsewhere', () => {
    renderTerm();
    fireEvent.click(trigger());
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(tip()).not.toBeInTheDocument();
    fireEvent.click(trigger());
    fireEvent.pointerDown(screen.getByText('outside'));
    expect(tip()).not.toBeInTheDocument();
  });

  it('opens after a short hover and stays while the pointer moves onto the card', () => {
    vi.useFakeTimers();
    renderTerm();
    fireEvent.pointerEnter(trigger());
    expect(tip()).not.toBeInTheDocument();
    act(() => void vi.advanceTimersByTime(200));
    fireEvent.pointerLeave(trigger());
    fireEvent.pointerEnter(tip()!);
    act(() => void vi.advanceTimersByTime(200));
    expect(tip()).toBeInTheDocument();
    fireEvent.pointerLeave(tip()!);
    act(() => void vi.advanceTimersByTime(200));
    expect(tip()).not.toBeInTheDocument();
  });

  it('has the same glossary entries and fields in both languages', () => {
    const shape = (g: Record<string, object>) =>
      Object.entries(g).map(([k, v]) => `${k}:${Object.keys(v).join(',')}`);
    expect(shape(vn.glossary)).toEqual(shape(en.glossary));
  });
});
