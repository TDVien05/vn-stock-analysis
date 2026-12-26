import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { CompanyImport } from './company-import';

const session = vi.hoisted(() => ({ role: 'admin' as 'admin' | 'user' }));
vi.mock('@/features/auth', () => ({
  useSession: () => ({ user: { id: 'u1', role: session.role }, status: 'authenticated' }),
}));

const fetchMock = vi.fn();
const answer = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const file = new File(['symbol'], 'a.csv', { type: 'text/csv' });

function show() {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient()}>
        <CompanyImport />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  fetchMock.mockReset();
  session.role = 'admin';
  vi.stubGlobal('fetch', fetchMock);
});

it('shows no form to a user who is not an admin', () => {
  session.role = 'user';
  show();
  expect(screen.getByText('Bạn không có quyền xem trang này.')).toBeInTheDocument();
  expect(screen.queryByLabelText('Chọn file CSV')).not.toBeInTheDocument();
});

it('checks first, writes after the confirm, and says so', async () => {
  show();
  fetchMock.mockResolvedValueOnce(answer(200, { dryRun: true, rows: 3 }));
  await userEvent.upload(screen.getByLabelText('Chọn file CSV'), file);
  const confirm = await screen.findByRole('button', { name: 'Nhập 3 mã' });
  expect(fetchMock.mock.calls[0][0]).toContain('/admin/market/company/import?dryRun=true');
  expect(fetchMock.mock.calls[0][1].body).toBe(file);
  expect(screen.getByRole('status')).toHaveTextContent('File hợp lệ: 3 mã.');
  expect(confirm).toHaveFocus();

  fetchMock.mockResolvedValueOnce(answer(200, { dryRun: false, rows: 3 }));
  await userEvent.click(confirm);
  const done = await screen.findByText('Đã nhập hồ sơ cho 3 mã.');
  expect(fetchMock.mock.calls[1][0]).toContain('dryRun=false');
  expect(done.closest('[role="status"]')).toHaveFocus();
});

it('lists the rejected lines with their messages and offers no import', async () => {
  show();
  fetchMock.mockResolvedValueOnce(
    answer(422, {
      error: { code: 'import_invalid', message: '' },
      errorCount: 12,
      rows: [
        { line: 2, code: 'unknown_symbol' },
        { line: 5, code: 'something_new' },
      ],
    }),
  );
  await userEvent.upload(screen.getByLabelText('Chọn file CSV'), file);
  const alert = await screen.findByRole('alert');
  expect(alert).toHaveTextContent('File có 12 dòng lỗi, chưa nhập gì.');
  expect(alert).toHaveTextContent('Dòng 2: Mã không có trong danh mục.');
  expect(alert).toHaveTextContent('Dòng 5: Dòng không hợp lệ.');
  expect(alert).toHaveTextContent('và 10 dòng khác');
  expect(alert).toHaveFocus();
  expect(screen.queryByRole('button', { name: /^Nhập \d/ })).not.toBeInTheDocument();
});

it('shows one line for another error', async () => {
  show();
  fetchMock.mockResolvedValueOnce(answer(400, { error: { code: 'import_header', message: '' } }));
  await userEvent.upload(screen.getByLabelText('Chọn file CSV'), file);
  expect(await screen.findByRole('alert')).toHaveTextContent('Dòng tiêu đề không khớp file mẫu.');
});
