import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import type { ComponentProps } from 'react';
import { describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { Sidebar } from './sidebar';

const session = vi.hoisted(() => ({ role: 'user' }));
vi.mock('@/features/auth', () => ({ useSession: () => ({ user: { role: session.role } }) }));
vi.mock('@/i18n/navigation', () => ({
  usePathname: () => '/admin/company',
  Link: (p: ComponentProps<'a'>) => <a {...p} />,
}));
vi.mock('./quick-search', () => ({ QuickSearch: () => null }));

const view = () =>
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <Sidebar />
    </NextIntlClientProvider>,
  );

describe('Sidebar', () => {
  it('groups the pages by purpose', () => {
    view();
    for (const g of ['Thị trường', 'Phân tích & theo dõi', 'Giao dịch của tôi']) {
      expect(screen.getByText(g)).toBeInTheDocument();
    }
    expect(screen.getAllByRole('link')).toHaveLength(9);
  });

  it('shows the company import link to admins only', () => {
    const { unmount } = view();
    expect(screen.queryByRole('link', { name: 'Nhập hồ sơ doanh nghiệp' })).not.toBeInTheDocument();
    unmount();
    session.role = 'admin';
    view();
    const link = screen.getByRole('link', { name: 'Nhập hồ sơ doanh nghiệp' });
    expect(link).toHaveAttribute('href', '/admin/company');
    expect(link).toHaveAttribute('aria-current', 'page');
  });
});
