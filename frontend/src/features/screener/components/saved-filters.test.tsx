import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { SavedFilters } from './saved-filters';

const h = vi.hoisted(() => ({ getFilters: vi.fn(), saveFilter: vi.fn(), deleteFilter: vi.fn() }));
vi.mock('../api/screener-api', () => h);
vi.mock('@/features/auth', () => ({
  useSession: () => ({ user: { id: 'u1' }, isAuthenticated: true, status: 'authenticated' }),
}));
vi.mock('@/i18n/navigation', () => ({ Link: 'a' }));

/** The second step: nothing is deleted before it. */
const confirm = () => {
  expect(h.deleteFilter).not.toHaveBeenCalled();
  return userEvent.click(screen.getByRole('button', { name: en.common.confirmDelete.confirm }));
};

const f = (id: string) => ({ id, name: `Filter ${id}`, criteria: { index: 'VN30' }, createdAt: '' });

beforeEach(() => {
  vi.clearAllMocks();
  let rows = [f('a'), f('b')];
  h.getFilters.mockImplementation(async () => ({ filters: rows, max: 20 }));
  h.deleteFilter.mockImplementation(async (id: string) => {
    rows = rows.filter((r) => r.id !== id);
  });
});

it('moves keyboard focus off a deleted filter to its neighbour, then to the name field', async () => {
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <SavedFilters current={{}} onApply={() => {}} />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
  const del = (id: string) => screen.findByRole('button', { name: `Delete filter Filter ${id}` });

  await userEvent.click(await del('a'));
  await confirm();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Filter b' })).toHaveFocus());

  h.deleteFilter.mockClear();
  await userEvent.click(await del('b'));
  await confirm();
  await waitFor(() => expect(document.getElementById('s-name')).toHaveFocus());
});

it('gives the focus back to the delete button when the delete fails', async () => {
  let fail: (e: Error) => void = () => {};
  h.deleteFilter.mockImplementation(() => new Promise((_, reject) => (fail = reject)));
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <SavedFilters current={{}} onApply={() => {}} />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
  const x = await screen.findByRole('button', { name: 'Delete filter Filter a' });
  await userEvent.click(x);
  await confirm();
  await waitFor(() => expect(h.deleteFilter).toHaveBeenCalled());
  fail(new Error('boom'));
  await waitFor(() => expect(screen.getByRole('button', { name: 'Delete filter Filter a' })).toHaveFocus());
});

it('shows the load error, not the empty text, when the filters cannot be loaded', async () => {
  h.getFilters.mockRejectedValueOnce(new Error('boom'));
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <SavedFilters current={{}} onApply={() => {}} />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
  expect(await screen.findByRole('alert')).toHaveTextContent(en.common.loadError.message);
  expect(screen.queryByText(en.screener.saved.empty)).not.toBeInTheDocument();
});
