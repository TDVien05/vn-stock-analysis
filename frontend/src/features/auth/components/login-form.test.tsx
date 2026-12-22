import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { useAuthStore } from '../store/auth-store';
import { LoginForm } from './login-form';

const replace = vi.fn();
vi.mock('@/i18n/navigation', () => ({
  useRouter: () => ({ replace }),
  Link: (props: { href: string; children: React.ReactNode }) => <a {...props} />,
}));
let search = 'next=/journal';
vi.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams(search) }));

const loginMock = vi.fn();
const optionsMock = vi.fn();
vi.mock('../api/auth-api', () => ({
  login: (...args: unknown[]) => loginMock(...args),
  authOptions: () => optionsMock(),
}));

function renderForm() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient()}>
        <LoginForm />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  search = 'next=/journal';
  optionsMock.mockResolvedValue({ registration: true, passwordReset: true, google: false });
  replace.mockReset();
  loginMock.mockReset();
  useAuthStore.setState({ accessToken: null, user: null, status: 'anonymous' });
});

describe('LoginForm', () => {
  it('shows validation messages for empty fields', async () => {
    renderForm();
    await userEvent.click(screen.getByRole('button', { name: 'Đăng nhập' }));
    expect(await screen.findByText('Vui lòng nhập email.')).toBeInTheDocument();
    expect(screen.getByText('Vui lòng nhập mật khẩu.')).toBeInTheDocument();
    expect(loginMock).not.toHaveBeenCalled();
  });

  it('signs in, stores the token in memory and redirects to ?next', async () => {
    loginMock.mockResolvedValue({
      accessToken: 'at-1',
      tokenType: 'Bearer',
      expiresAt: new Date().toISOString(),
      user: { id: 'u1', email: 'a@b.vn', fullName: 'A', role: 'user', hasPassword: true },
    });
    renderForm();
    await userEvent.type(screen.getByLabelText('Email'), 'a@b.vn');
    await userEvent.type(screen.getByLabelText('Mật khẩu'), 'secret');
    await userEvent.click(screen.getByRole('button', { name: 'Đăng nhập' }));

    await waitFor(() => expect(replace).toHaveBeenCalledWith('/journal'));
    expect(loginMock).toHaveBeenCalledWith({ email: 'a@b.vn', password: 'secret' });
    expect(useAuthStore.getState().accessToken).toBe('at-1');
    expect(window.localStorage.length).toBe(0);
  });

  it('confirms a password reset with a status notice', () => {
    search = 'reset=1';
    renderForm();
    expect(screen.getByRole('status')).toHaveTextContent('Đã đặt mật khẩu mới. Hãy đăng nhập lại.');
  });

  it('shows the backend error message', async () => {
    loginMock.mockRejectedValue(new ApiError(401, 'invalid_credentials', ''));
    renderForm();
    await userEvent.type(screen.getByLabelText('Email'), 'a@b.vn');
    await userEvent.type(screen.getByLabelText('Mật khẩu'), 'bad');
    await userEvent.click(screen.getByRole('button', { name: 'Đăng nhập' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Email hoặc mật khẩu không đúng.');
  });

  it('toggles password visibility', async () => {
    renderForm();
    const pw = screen.getByLabelText('Mật khẩu');
    expect(pw).toHaveAttribute('type', 'password');
    await userEvent.click(screen.getByRole('button', { name: 'Hiện mật khẩu' }));
    expect(pw).toHaveAttribute('type', 'text');
  });

  it('hides the Google button unless the backend turned it on', async () => {
    renderForm();
    await screen.findByText('Quên mật khẩu?');
    expect(screen.queryByRole('link', { name: /Google/ })).not.toBeInTheDocument();
  });

  it('shows the Google button as a plain link to the start route', async () => {
    optionsMock.mockResolvedValue({ registration: true, passwordReset: true, google: true });
    renderForm();
    const link = await screen.findByRole('link', { name: 'Tiếp tục với Google' });
    expect(link).toHaveAttribute('href', '/api/v1/auth/google/start?locale=vi');
    expect(screen.getByText('hoặc')).toBeInTheDocument();
  });

  it.each([
    ['google_failed', 'Không đăng nhập được bằng Google. Vui lòng thử lại.'],
    ['google_denied', 'Bạn đã huỷ đăng nhập bằng Google.'],
    ['google_unavailable', 'Đăng nhập bằng Google chưa được bật.'],
    ['registration_closed', 'Đăng ký tài khoản mới đang đóng, nên không tạo được tài khoản từ Google.'],
  ])('maps ?error=%s to a message', async (code, text) => {
    search = `error=${code}`;
    renderForm();
    expect(await screen.findByRole('alert')).toHaveTextContent(text);
  });

  it('ignores unknown error codes', async () => {
    search = 'error=<script>';
    renderForm();
    await screen.findByText('Quên mật khẩu?');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
