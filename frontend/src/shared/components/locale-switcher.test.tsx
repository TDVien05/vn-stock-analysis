import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { LocaleSwitcher } from './locale-switcher';

const switchTo = vi.fn();
let pending = false;
vi.mock('@/shared/hooks/use-locale-switch', () => ({
  useLocaleSwitch: () => ({ locale: 'vi', locales: ['vi', 'en'], switchTo, pending }),
}));

function renderSwitcher() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <LocaleSwitcher />
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  pending = false;
});

describe('LocaleSwitcher', () => {
  it('names the group with the language message', () => {
    renderSwitcher();
    expect(screen.getByRole('group', { name: 'Ngôn ngữ' })).toBeInTheDocument();
  });

  it('marks the current locale as pressed and the other as not pressed', () => {
    renderSwitcher();
    expect(screen.getByRole('button', { name: 'Tiếng Việt' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'English' })).toHaveAttribute('aria-pressed', 'false');
  });

  it('switches to English when the English button is clicked', async () => {
    renderSwitcher();
    await userEvent.click(screen.getByRole('button', { name: 'English' }));
    expect(switchTo).toHaveBeenCalledWith('en');
  });

  it('disables both buttons while a locale switch is pending', () => {
    pending = true;
    renderSwitcher();
    expect(screen.getByRole('button', { name: 'Tiếng Việt' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'English' })).toBeDisabled();
  });
});
