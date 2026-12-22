import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ComponentProps } from 'react';
import { describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { SidebarShell } from './sidebar-shell';

vi.mock('@/features/auth', () => ({ useSession: () => ({ user: null }) }));
vi.mock('@/i18n/navigation', () => ({
  usePathname: () => '/stocks',
  Link: (p: ComponentProps<'a'>) => <a {...p} />,
}));
vi.mock('./quick-search', () => ({ QuickSearch: () => <input aria-label="search box" /> }));

describe('SidebarShell', () => {
  it('folds to icons, keeps link names for screen readers, and remembers the choice', async () => {
    render(
      <NextIntlClientProvider locale="vi" messages={messages}>
        <SidebarShell initialCollapsed={false} brand="Brand" account="Wide" accountCompact="Narrow" tools={null}>
          <main />
        </SidebarShell>
      </NextIntlClientProvider>,
    );
    expect(screen.getByText('Brand')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Thu gọn thanh bên' }));

    expect(screen.queryByText('Brand')).not.toBeInTheDocument();
    expect(screen.getByText('Narrow')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cổ phiếu' })).toHaveAttribute('title', 'Cổ phiếu');
    expect(screen.queryByLabelText('search box')).not.toBeInTheDocument();
    expect(document.cookie).toContain('sidebar-collapsed=1');

    // The search icon asks for the full width back.
    await userEvent.click(screen.getByRole('button', { name: 'Tìm mã, công ty' }));
    expect(screen.getByLabelText('search box')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Thu gọn thanh bên' })).toHaveAttribute('aria-expanded', 'true');
    expect(document.cookie).toContain('sidebar-collapsed=0');
  });
});
