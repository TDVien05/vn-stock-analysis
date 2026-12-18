import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { LandingView } from './landing-view';

const session = { isAuthenticated: false };
vi.mock('@/features/auth', () => ({ useSession: () => session }));
vi.mock('@/features/dashboard', () => ({
  useIndexSnapshot: () => ({ data: undefined }),
  useIndexSeries: () => ({ data: undefined }),
  useMarketStatus: () => ({ data: undefined }),
}));
vi.mock('@/i18n/navigation', () => ({
  Link: ({ href, children, ...rest }: { href: string; children: ReactNode }) => (
    <a href={href} {...rest}>
      {children}
    </a>
  ),
}));
vi.mock('@/shared/hooks/use-locale-switch', () => ({
  useLocaleSwitch: () => ({ locale: 'vi', locales: ['vi', 'en'], switchTo: vi.fn(), pending: false }),
}));

beforeEach(() => {
  session.isAuthenticated = false;
});

function renderLanding() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <LandingView />
    </NextIntlClientProvider>,
  );
}

describe('LandingView', () => {
  it('shows the headline, guest calls to action and the no-real-orders note', () => {
    renderLanding();
    const h1 = screen.getByRole('heading', { level: 1 });
    expect(h1).toHaveTextContent('Đọc thị trường bằng dữ liệu,');
    expect(h1).toHaveTextContent('không bằng cảm tính.');
    const main = screen.getByRole('main');
    expect(within(main).getAllByRole('link', { name: /Xem thị trường/ })[0]).toHaveAttribute(
      'href',
      '/dashboard',
    );
    expect(within(main).getAllByRole('link', { name: 'Đăng nhập' })[0]).toHaveAttribute('href', '/login');
    expect(screen.getByText(/Không đặt lệnh thật, không giữ tiền/)).toBeInTheDocument();
  });

  it('sends signed-in users to the dashboard', () => {
    session.isAuthenticated = true;
    renderLanding();
    expect(screen.getAllByRole('link', { name: /Vào bảng điều khiển/ }).length).toBeGreaterThan(0);
    expect(screen.queryByRole('link', { name: 'Đăng nhập' })).toBeNull();
  });

  it('is always light, through the landing class on the root element', () => {
    const { container } = renderLanding();
    expect(container.firstElementChild).toHaveClass('landing');
  });

  it('lists the four modules and marks the illustrations as not real data', () => {
    renderLanding();
    const features = document.getElementById('features');
    expect(features).toBeInTheDocument();
    const section = within(features as HTMLElement);
    const titles = [
      'Bảng giá realtime',
      'Biểu đồ nến và chỉ báo',
      'Phân tích theo phong cách',
      'Nhật ký và chơi ảo',
    ];
    for (const title of titles) {
      expect(section.getByRole('heading', { name: title })).toBeInTheDocument();
    }
    expect(
      section.getByText('Hình minh hoạ, số liệu trong hình không phải dữ liệu thật.'),
    ).toBeInTheDocument();
  });

  it('shows a dash, not made-up numbers, when there is no index data', () => {
    renderLanding();
    expect(screen.getByText('Chưa có dữ liệu')).toBeInTheDocument();
    expect(screen.getAllByText('—').length).toBeGreaterThan(0);
  });

  it('switches the how-it-works tabs', async () => {
    renderLanding();
    const tab = screen.getByRole('tab', { name: /Phân tích/ });
    await userEvent.click(tab);
    expect(tab).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tabpanel')).toHaveTextContent('Đặt số liệu cạnh nhau');
  });
});
