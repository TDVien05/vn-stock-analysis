import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { ThemeProvider } from 'next-themes';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { ThemeToggle } from './theme-toggle';

function renderToggle() {
  return render(
    <ThemeProvider attribute="class" defaultTheme="dark" enableSystem={false}>
      <NextIntlClientProvider locale="en" messages={en}>
        <ThemeToggle />
      </NextIntlClientProvider>
    </ThemeProvider>,
  );
}

beforeEach(() => {
  localStorage.clear();
  document.documentElement.className = '';
  // next-themes asks for the OS theme even when it is not used.
  vi.stubGlobal(
    'matchMedia',
    vi.fn().mockReturnValue({ matches: false, addListener: vi.fn(), removeListener: vi.fn() }),
  );
});

describe('ThemeToggle', () => {
  it('starts dark, switches to light and back, and remembers the choice', async () => {
    renderToggle();
    const root = document.documentElement;
    await waitFor(() => expect(root).toHaveClass('dark'));

    const button = screen.getByRole('button', { name: en.common.toggleTheme });
    fireEvent.click(button);
    await waitFor(() => expect(root).toHaveClass('light'));
    expect(root).not.toHaveClass('dark');
    expect(localStorage.getItem('theme')).toBe('light');

    fireEvent.click(button);
    await waitFor(() => expect(root).toHaveClass('dark'));
  });
});
