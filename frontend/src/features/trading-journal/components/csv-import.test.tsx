import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { CsvImport } from './csv-import';

const fetchMock = vi.fn();
const onImported = vi.fn();
const answer = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

beforeEach(() => {
  fetchMock.mockReset();
  onImported.mockReset();
  vi.stubGlobal('fetch', fetchMock);
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient()}>
        <CsvImport onImported={onImported} onClose={() => {}} />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
});

const file = new File(['date,symbol'], 'a.csv', { type: 'text/csv' });
const choose = () => userEvent.upload(screen.getByLabelText('Chọn tệp CSV'), file);

it('checks first and writes only after the second click', async () => {
  fetchMock.mockResolvedValueOnce(answer(200, { dryRun: true, rows: 3, added: 2, duplicates: 1 }));
  await choose();
  const confirm = await screen.findByRole('button', { name: 'Nhập 2 giao dịch' });
  expect(fetchMock.mock.calls[0][0]).toContain('/journal/import?dryRun=true');
  expect(fetchMock.mock.calls[0][1].body).toBe(file); // the file itself, not JSON
  expect(onImported).not.toHaveBeenCalled();

  fetchMock.mockResolvedValueOnce(answer(200, { dryRun: false, rows: 3, added: 2, duplicates: 1 }));
  await userEvent.click(confirm);
  expect(await screen.findByText('Đã thêm 2 giao dịch.')).toBeInTheDocument();
  expect(fetchMock.mock.calls[1][0]).toContain('dryRun=false');
  expect(onImported).toHaveBeenCalledOnce();
});

it('lists the rejected lines and offers no import', async () => {
  fetchMock.mockResolvedValueOnce(
    answer(422, {
      error: { code: 'import_invalid', message: '' },
      rows: [
        { line: 4, code: 'oversell' },
        { line: 7, code: 'something_new' },
      ],
      errorCount: 60,
    }),
  );
  await choose();
  const alert = await screen.findByRole('alert');
  expect(alert).toHaveTextContent('Dòng 4: bán nhiều hơn số đang có.');
  expect(alert).toHaveTextContent('Dòng 7: dữ liệu không hợp lệ.');
  expect(alert).toHaveTextContent('và 58 dòng khác');
  expect(screen.queryByRole('button', { name: /^Nhập \d/ })).not.toBeInTheDocument();
});
