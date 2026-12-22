import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { useAuthStore } from '../store/auth-store';
import { AccountView } from './account-view';
import { ForgotPasswordForm, ResetPasswordForm } from './password-reset';
import { RegisterForm } from './register-form';

const replace = vi.fn();
vi.mock('@/i18n/navigation', () => ({
  useRouter: () => ({ replace }),
  Link: ({ href, children, className }: { href: string; children: ReactNode; className?: string }) => (
    <a href={href} className={className}>
      {children}
    </a>
  ),
}));
vi.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams('next=/journal') }));

const api = vi.hoisted(() => ({
  authOptions: vi.fn(),
  registerAccount: vi.fn(),
  forgotPassword: vi.fn(),
  resetPassword: vi.fn(),
  updateProfile: vi.fn(),
  changePassword: vi.fn(),
}));
vi.mock('../api/auth-api', () => api);

const user = { id: 'u1', email: 'a@b.vn', fullName: 'An', role: 'user' as const, hasPassword: true };
const session = { accessToken: 'new', tokenType: 'Bearer' as const, expiresAt: '', user };

function show(node: ReactNode) {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient()}>{node}</QueryClientProvider>
    </NextIntlClientProvider>,
  );
}
const type = (label: string, text: string) => userEvent.type(screen.getByLabelText(label), text);
const press = (name: string) => userEvent.click(screen.getByRole('button', { name }));

beforeEach(() => {
  vi.resetAllMocks();
  api.authOptions.mockResolvedValue({ registration: true, passwordReset: true, google: false });
  useAuthStore.setState({ accessToken: 'old', user, status: 'authenticated' });
});

describe('RegisterForm', () => {
  it('checks the password rule, then signs in and follows ?next', async () => {
    api.registerAccount.mockResolvedValue(session);
    show(<RegisterForm />);
    await type('Họ tên', 'An');
    await type('Email', 'a@b.vn');
    await type('Mật khẩu', 'short');
    await press('Tạo tài khoản');
    expect(await screen.findByText('Mật khẩu cần ít nhất 8 ký tự.')).toBeInTheDocument();
    expect(api.registerAccount).not.toHaveBeenCalled();

    await type('Mật khẩu', '-enough');
    await press('Tạo tài khoản');
    await waitFor(() => expect(replace).toHaveBeenCalledWith('/journal'));
    expect(useAuthStore.getState().accessToken).toBe('new');
  });

  it('underlines the sign-in link in the sentence all the time, not only on hover', async () => {
    show(<RegisterForm />);
    expect(await screen.findByRole('link', { name: 'Đăng nhập' })).toHaveClass('underline');
  });

  it('shows no form when sign-up is closed', async () => {
    api.authOptions.mockResolvedValue({ registration: false, passwordReset: true, google: false });
    show(<RegisterForm />);
    expect(await screen.findByText('Hiện không nhận đăng ký tài khoản mới.')).toBeInTheDocument();
    expect(screen.queryByLabelText('Email')).not.toBeInTheDocument();
  });
});

describe('password reset', () => {
  it('asks by email without saying whether the account exists', async () => {
    api.forgotPassword.mockResolvedValue(undefined);
    show(<ForgotPasswordForm />);
    await type('Email', 'a@b.vn');
    await press('Gửi liên kết');
    expect(await screen.findByRole('status')).toHaveTextContent('Nếu email này có tài khoản');
    expect(api.forgotPassword).toHaveBeenCalledWith({ email: 'a@b.vn', locale: 'vi' });
  });

  it('sends the token of the URL fragment and signs out', async () => {
    window.location.hash = '#token=tok-1';
    api.resetPassword.mockResolvedValue(undefined);
    show(<ResetPasswordForm />);
    await type('Mật khẩu mới', 'long-enough');
    await press('Đặt mật khẩu');
    await waitFor(() => expect(replace).toHaveBeenCalledWith('/login?reset=1'));
    expect(api.resetPassword).toHaveBeenCalledWith({ token: 'tok-1', password: 'long-enough' });
    expect(useAuthStore.getState().status).toBe('anonymous');
  });
});

describe('AccountView', () => {
  it('saves the name into the session', async () => {
    api.updateProfile.mockResolvedValue({ ...user, fullName: 'An Bình' });
    show(<AccountView />);
    await type('Họ tên', ' Bình');
    await press('Lưu hồ sơ');
    expect(await screen.findByText('Đã lưu hồ sơ.')).toBeInTheDocument();
    expect(useAuthStore.getState().user?.fullName).toBe('An Bình');
  });

  it('reports a wrong current password and keeps the session', async () => {
    api.changePassword.mockRejectedValue(new ApiError(400, 'wrong_password', ''));
    show(<AccountView />);
    await type('Mật khẩu hiện tại', 'whatever');
    await type('Mật khẩu mới', 'long-enough');
    await press('Đổi mật khẩu');
    expect(await screen.findByRole('alert')).toHaveTextContent('Mật khẩu hiện tại không đúng.');
    expect(useAuthStore.getState().accessToken).toBe('old');
  });

  it('replaces the password form for an account without a password', async () => {
    useAuthStore.setState({ user: { ...user, hasPassword: false } });
    show(<AccountView />);
    expect(screen.getByText(/chưa có mật khẩu/)).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Quên mật khẩu?' })).toHaveAttribute('href', '/forgot-password');
    expect(screen.queryByLabelText('Mật khẩu hiện tại')).not.toBeInTheDocument();
  });

  it('only says Google is used when reset by mail is off', async () => {
    api.authOptions.mockResolvedValue({ registration: true, passwordReset: false, google: true });
    useAuthStore.setState({ user: { ...user, hasPassword: false } });
    show(<AccountView />);
    expect(await screen.findByText(/đăng nhập bằng Google như bình thường/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Quên mật khẩu?' })).not.toBeInTheDocument();
  });
});

describe('Google button on the register form', () => {
  it('appears only when enabled', async () => {
    show(<RegisterForm />);
    await screen.findByRole('button', { name: 'Tạo tài khoản' });
    expect(screen.queryByRole('link', { name: /Google/ })).not.toBeInTheDocument();
  });

  it('links to the start route', async () => {
    api.authOptions.mockResolvedValue({ registration: true, passwordReset: true, google: true });
    show(<RegisterForm />);
    expect(await screen.findByRole('link', { name: 'Tiếp tục với Google' })).toHaveAttribute(
      'href',
      '/api/v1/auth/google/start?locale=vi',
    );
  });
});
