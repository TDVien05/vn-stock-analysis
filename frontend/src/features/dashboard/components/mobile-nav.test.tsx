import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ComponentProps } from 'react';
import { describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/en.json';
import { MobileNav } from './mobile-nav';

vi.mock('@/i18n/navigation', () => ({
  usePathname: () => '/stocks',
  useRouter: () => ({ push: vi.fn() }),
  Link: (p: ComponentProps<'a'>) => <a {...p} onClick={(e) => e.preventDefault()} />,
}));
vi.mock('./quick-search', () => ({ QuickSearch: () => null }));
// jsdom has no modal dialogs.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true;
};
HTMLDialogElement.prototype.close = function () {
  this.open = false;
};

describe('MobileNav', () => {
  it('opens the menu and closes it once a page is chosen', async () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <MobileNav />
      </NextIntlClientProvider>,
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Open menu' }));
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: messages.nav.stocks })).toHaveAttribute('aria-current', 'page');
    await userEvent.click(screen.getByRole('link', { name: messages.nav.journal }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
