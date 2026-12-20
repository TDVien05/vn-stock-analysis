import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { SavedPanel } from './saved-panel';

vi.mock('@/features/auth', () => ({ useSession: () => ({ user: { id: 'u1' }, isAuthenticated: true }) }));

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const item = {
  id: 's1',
  symbol: 'FPT',
  style: 'swing',
  margin: true,
  locale: 'en',
  verdict: 'not_yet',
  generatedAt: '2026-12-12T08:00:00Z',
  savedAt: '2026-12-12T08:00:01Z',
  hasChart: true,
  chartCapturedAt: '2026-12-12T08:00:05Z',
};
const full = {
  ...item,
  text: 'Overview\nThe close is 2.8% above SMA20.',
  sections: ['Overview'],
  model: 'test/chat',
  technical: null,
  data: { state: 'closed', sessionDate: '2026-12-11' },
  criteria: [{ code: 'trend_short', status: 'met', checks: [] }],
  droppedParts: 0,
  savedId: 's1',
};

function renderPanel() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <NextIntlClientProvider locale="en" messages={en}>
        <SavedPanel symbol="FPT" />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

/** Answers by method and path; the list can change after a delete. */
function api(state: { list: unknown[] }) {
  return vi.fn(async (url: string, init?: RequestInit) => {
    const method = init?.method ?? 'GET';
    if (method === 'DELETE') {
      state.list = [];
      return new Response(null, { status: 204 });
    }
    if (url.includes('/chart'))
      return new Response(new Blob(['png'], { type: 'image/png' }), { status: 200 });
    if (url.includes('/insight/saved/s1')) return json(200, full);
    return json(200, state.list);
  });
}

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => 'blob:chart');
  URL.revokeObjectURL = vi.fn();
});
afterEach(() => vi.unstubAllGlobals());

describe('SavedPanel', () => {
  it('lists the kept readings without their text, and says how many are kept', async () => {
    const fetchMock = api({ list: [item] });
    vi.stubGlobal('fetch', fetchMock);
    renderPanel();
    expect(await screen.findByText(/Swing/)).toHaveTextContent(
      `with margin · ${en.insight.saved.verdict.not_yet}`,
    );
    expect(screen.getByText(/Keeps your 50 most recent readings, visible only to you/)).toBeInTheDocument();
    expect(screen.queryByText(/above SMA20/)).not.toBeInTheDocument();
    expect(String(fetchMock.mock.calls[0][0])).toContain('/insight/saved?symbol=FPT');
  });

  it('opens a reading with its text, grades, chart picture and the disclaimer', async () => {
    vi.stubGlobal('fetch', api({ list: [item] }));
    renderPanel();
    fireEvent.click(await screen.findByRole('button', { name: /Swing/ }));
    expect(await screen.findByText(/The close is 2.8% above SMA20/)).toBeInTheDocument();
    expect(screen.getByText(en.common.aiDisclaimer)).toBeInTheDocument();
    expect(screen.getByText(en.insight.criteria.names.trend_short)).toBeInTheDocument();
    const img = await screen.findByRole('img', { name: /FPT price chart/ });
    await waitFor(() => expect(img).toHaveAttribute('src', 'blob:chart'));
    expect(screen.getByText(/Taken /)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Swing/ })); // collapse
    expect(screen.queryByText(/above SMA20/)).not.toBeInTheDocument();
    expect(URL.revokeObjectURL).toHaveBeenCalled();
  });

  it('deletes only after the confirmation', async () => {
    const state = { list: [item] as unknown[] };
    const fetchMock = api(state);
    vi.stubGlobal('fetch', fetchMock);
    renderPanel();
    fireEvent.click(await screen.findByRole('button', { name: /^Delete reading from / }));
    expect(fetchMock.mock.calls.some((c) => c[1]?.method === 'DELETE')).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: en.insight.saved.confirmDelete }));
    expect(await screen.findByText(en.insight.saved.empty)).toBeInTheDocument();
    const del = fetchMock.mock.calls.find((c) => c[1]?.method === 'DELETE');
    expect(String(del?.[0])).toContain('/insight/saved/s1');
  });

  it('moves keyboard focus to the confirmation and back to the bin on cancel', async () => {
    vi.stubGlobal('fetch', api({ list: [item] }));
    renderPanel();
    const bin = await screen.findByRole('button', { name: /^Delete reading from .*2026/ });
    fireEvent.click(bin);
    expect(screen.getByRole('button', { name: en.insight.saved.confirmDelete })).toHaveFocus();
    fireEvent.click(screen.getByRole('button', { name: en.insight.saved.cancel }));
    expect(await screen.findByRole('button', { name: /^Delete reading from / })).toHaveFocus();
  });

  it('shows the empty and the error states', async () => {
    vi.stubGlobal('fetch', api({ list: [] }));
    const { unmount } = renderPanel();
    expect(await screen.findByText(en.insight.saved.empty)).toBeInTheDocument();
    unmount();
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(500, { error: { code: 'internal_error', message: 'x' } })),
    );
    renderPanel();
    expect(await screen.findByRole('alert')).toHaveTextContent(en.insight.saved.error);
  });
});
