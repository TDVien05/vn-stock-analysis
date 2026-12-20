import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { useAuthStore } from '../store/auth-store';
import { AccountMenu } from './account-menu';

const switchTo = vi.fn();
const push = vi.fn();
vi.mock('@/shared/hooks/use-locale-switch', () => ({
  useLocaleSwitch: () => ({ locale: 'vi', locales: ['vi', 'en'], switchTo, pending: false }),
}));
vi.mock('@/i18n/navigation', () => ({ useRouter: () => ({ push }) }));
const logoutMock = vi.fn().mockResolvedValue(undefined);
vi.mock('../api/auth-api', () => ({ logout: () => logoutMock() }));

function renderMenu() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient()}>
        <AccountMenu />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  useAuthStore.setState({
    accessToken: 'at',
    status: 'authenticated',
    user: { id: 'u1', email: 'vien@example.com', fullName: 'Doan Vien', role: 'user', hasPassword: true },
  });
});

describe('AccountMenu', () => {
  it('shows one compact row with initials and name; menu opens on click', async () => {
    renderMenu();
    expect(screen.getByText('DV')).toBeInTheDocument();
    expect(screen.getByText('Doan Vien')).toBeInTheDocument();
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Tài khoản và cài đặt' }));
    expect(screen.getByRole('menu')).toBeInTheDocument();
  });

  it('switches language and signs out from the menu', async () => {
    renderMenu();
    await userEvent.click(screen.getByRole('button', { name: 'Tài khoản và cài đặt' }));
    await userEvent.click(screen.getByRole('menuitemradio', { name: 'English' }));
    expect(switchTo).toHaveBeenCalledWith('en');

    await userEvent.click(screen.getByRole('button', { name: 'Tài khoản và cài đặt' }));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Đăng xuất' }));
    expect(logoutMock).toHaveBeenCalled();
  });

  it('rotates the trigger chevron only while the menu is open', async () => {
    renderMenu();
    const trigger = screen.getByRole('button', { name: 'Tài khoản và cài đặt' });
    const chevron = trigger.querySelector('svg');
    expect(chevron).not.toHaveClass('rotate-180');
    await userEvent.click(trigger);
    expect(chevron).toHaveClass('rotate-180');
    await userEvent.keyboard('{Escape}');
    expect(chevron).not.toHaveClass('rotate-180');
  });

  it('closes on Escape', async () => {
    renderMenu();
    await userEvent.click(screen.getByRole('button', { name: 'Tài khoản và cài đặt' }));
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
  });

  it('offers sign-in to guests', async () => {
    useAuthStore.setState({ accessToken: null, user: null, status: 'anonymous' });
    renderMenu();
    expect(screen.getByText('Khách')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Tài khoản và cài đặt' }));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Đăng nhập' }));
    expect(push).toHaveBeenCalledWith('/login');
  });
});
