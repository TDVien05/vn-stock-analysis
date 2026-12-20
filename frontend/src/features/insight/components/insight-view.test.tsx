import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { InsightView } from './insight-view';

const session = vi.hoisted(() => ({ isAuthenticated: true, user: undefined as { id: string } | undefined }));
vi.mock('@/features/auth', () => ({ useSession: () => session }));
const capture = vi.hoisted(() => vi.fn());
vi.mock('@/shared/utils/capture-svg', () => ({ captureChartPng: capture }));
vi.mock('@/features/stocks', () => ({
  useStreamingSymbols: () => ({ data: ['FPT'] }),
  PriceChartPanel: ({ symbol, initial }: { symbol: string; initial: object }) => (
    <div data-testid="price-chart">{`${symbol} ${JSON.stringify(initial)}`}</div>
  ),
}));

class NoopResizeObserver {
  observe() {}
  disconnect() {}
}
vi.mock('@/i18n/navigation', () => ({
  useRouter: () => ({ replace: vi.fn(), push: vi.fn() }),
  Link: ({ href, children }: { href: string; children: React.ReactNode }) => <a href={href}>{children}</a>,
}));

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const tech = {
  bars: 246,
  lastDate: '2026-12-11',
  lastClose: 47.6,
  sma20: 46.3,
  sma50: 51.09,
  sma200: 61.31,
  vsSma20: 2.8,
  vsSma50: -6.8,
  vsSma200: -22.4,
  rsi14: 47.8,
  macd: -0.974,
  macdSignal: -1.66,
  macdHistogram: 0.686,
  atr14Pct: 3.71,
  volumeRatio20: 0.59,
  avgVolume20: 13922530,
  high20: 49.85,
  low20: 43.06,
  vsHigh20: -4.5,
  vsLow20: 10.5,
  high60: 66.47,
  low60: 43.06,
  vsHigh60: -28.4,
  vsLow60: 10.5,
  change20: -1.7,
  change60: -27.9,
  change120: -24.1,
  change250: null,
  adx14: 31.2,
  plusDi: 18.4,
  minusDi: 27.9,
  bbUpper: 49.1,
  bbLower: 43.5,
  bbWidthPct: 12.1,
  bbWidthRank120: 55,
  obv20Pct: 12.4,
  rangePos60: 19.4,
  drawdownMaxPct: -53.2,
  drawdownNowPct: -41.3,
  avgValue20: 812.4,
  support: 44.1,
  resistance: null,
  vsSupport: 7.9,
  vsResistance: null,
  vsIndex20: -3.4,
  vsIndex60: -12.6,
  vsIndex120: null,
  vsIndex250: null,
  signals: [
    { group: 'trend', bias: 'negative', code: 'trend_down' },
    { group: 'volatility', bias: '', code: 'normal_volatility' },
  ],
};
const checks = [
  {
    code: 'close_above_sma200',
    pass: false,
    values: [
      { name: 'close', value: 47.6 },
      { name: 'sma200', value: 61.31 },
    ],
  },
  {
    code: 'sma50_above_sma200',
    pass: false,
    values: [
      { name: 'sma50', value: 51.09 },
      { name: 'sma200', value: 61.31 },
    ],
  },
];
const criteria = {
  long_term: [
    { code: 'trend_long', status: 'not_met', checks },
    { code: 'change_long', status: 'no_data', checks: [] },
  ],
  cyclical: [{ code: 'momentum', status: 'partial', checks: [] }],
  swing: [{ code: 'trend_short', status: 'met', checks: [] }],
};
const snapshot = {
  symbol: 'FPT',
  technical: tech,
  data: { state: 'closed', sessionDate: '2026-12-11' },
  criteria,
};
const analysis = {
  symbol: 'FPT',
  style: 'swing',
  margin: true,
  locale: 'en',
  text: 'Overview\nThe close is 2.8% above SMA20.\nRisks\n- Volatility: 3.71% a day.',
  sections: ['Overview', 'Risks'],
  model: 'test/chat',
  generatedAt: '2026-12-12T08:00:00Z',
  technical: tech,
  data: { state: 'closed', sessionDate: '2026-12-11' },
  criteria: criteria.swing,
  droppedParts: 0,
};

function renderView() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  // A new element each time: an identical one would let React skip the render.
  const ui = () => (
    <QueryClientProvider client={qc}>
      <NextIntlClientProvider locale="en" messages={en}>
        <InsightView initialSymbol="FPT" />
      </NextIntlClientProvider>
    </QueryClientProvider>
  );
  const view = render(ui());
  return { ...view, again: () => view.rerender(ui()) };
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', NoopResizeObserver);
  capture.mockReset();
  capture.mockResolvedValue(new Blob(['png'], { type: 'image/png' }));
});

afterEach(() => {
  vi.unstubAllGlobals();
  session.isAuthenticated = true;
  session.user = undefined;
});

describe('InsightView', () => {
  it('shows the computed indicators and the price chart before any AI call', async () => {
    const fetchMock = vi.fn().mockResolvedValue(json(200, snapshot));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    expect(await screen.findByText('47.60')).toBeInTheDocument();
    expect(screen.getByText('-22.4%')).toBeInTheDocument(); // close vs SMA200
    expect(screen.getByText('Negative')).toBeInTheDocument();
    expect(screen.getByText(/ADX is 31\.2/)).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1); // the snapshot only: the AI runs on request
    // The price chart comes from the stocks feature, with the same indicators as the table.
    expect(screen.getByTestId('price-chart')).toHaveTextContent('FPT {"ma":true,"rsi":true,"macd":true}');
    expect(screen.getAllByText(en.common.aiDisclaimer)).toHaveLength(2); // the reading and the questions
  });

  it('sends the chosen style and margin, and shows the reading with the disclaimer', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(200, snapshot))
      .mockResolvedValueOnce(json(200, analysis));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.styles.swing.label }));
    fireEvent.click(screen.getByRole('button', { name: new RegExp(en.insight.reading.margin) }));
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));

    expect(await screen.findByText(/The close is 2.8% above SMA20/)).toBeInTheDocument();
    // The reading is split into its sections, each with a heading.
    expect(screen.getByRole('heading', { name: 'Overview' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Risks' })).toBeInTheDocument();
    expect(screen.getByText('Volatility:', { exact: false })).toBeInTheDocument();
    const [url, init] = fetchMock.mock.calls[1] as [string, RequestInit];
    expect(url).toContain('/insight/FPT/analysis');
    expect(JSON.parse(init.body as string)).toEqual({ style: 'swing', margin: true, locale: 'en' });
    expect(screen.getAllByText(en.common.aiDisclaimer)).toHaveLength(2); // the reading and the questions
  });

  /** Answers the snapshot, the analysis and the chart upload by their path; returns the calls made. */
  function routed(saved: { savedId: string | null; hasChart: boolean }, upload = 200) {
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === 'PUT')
        return upload === 200
          ? json(200, { hasChart: true })
          : json(upload, { error: { code: 'x', message: 'x' } });
      if (url.endsWith('/analysis')) return json(200, { ...analysis, ...saved });
      return json(200, snapshot);
    });
    vi.stubGlobal('fetch', fetchMock);
    return fetchMock;
  }
  const analyzeOnce = async () => {
    renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    await screen.findByText(/The close is 2.8% above SMA20/);
  };

  it('uploads the picture of the chart taken at the click for the reading that was kept', async () => {
    const fetchMock = routed({ savedId: 's1', hasChart: false });
    await analyzeOnce();
    await waitFor(() => expect(fetchMock.mock.calls.some((c) => c[1]?.method === 'PUT')).toBe(true));
    const put = fetchMock.mock.calls.find((c) => c[1]?.method === 'PUT') as [string, RequestInit];
    expect(put[0]).toContain('/insight/saved/s1/chart');
    expect(put[1].body).toBeInstanceOf(Blob);
    expect(capture).toHaveBeenCalledTimes(1);
    expect(screen.queryByText(en.insight.reading.chartNotSaved)).not.toBeInTheDocument();
  });

  it('still uploads the picture when the page was left while the AI worked', async () => {
    let answer: (r: Response) => void = () => {};
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === 'PUT') return json(200, { hasChart: true });
      if (url.endsWith('/analysis')) return new Promise<Response>((res) => (answer = res));
      return json(200, snapshot);
    });
    vi.stubGlobal('fetch', fetchMock);
    const view = renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    await waitFor(() =>
      expect(fetchMock.mock.calls.some((c) => String(c[0]).endsWith('/analysis'))).toBe(true),
    );
    view.unmount();
    answer(json(200, { ...analysis, savedId: 's1', hasChart: false }));
    await waitFor(() => expect(fetchMock.mock.calls.some((c) => c[1]?.method === 'PUT')).toBe(true));
  });

  it('takes the private reading and answers off the screen when the session ends', async () => {
    session.user = { id: 'u1' };
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url.endsWith('/analysis')
          ? json(200, { ...analysis, savedId: null })
          : url.endsWith('/ask')
            ? json(200, {
                symbol: 'FPT',
                question: 'How is the trend?',
                answer: 'Private answer.',
                model: 'm',
                generatedAt: '2026-12-12T08:00:00Z',
                data: { state: 'closed', sessionDate: '2026-12-11' },
                droppedParts: 0,
              })
            : json(200, snapshot),
      ),
    );
    const view = renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    await screen.findByText(/test\/chat/); // the reading's own line
    fireEvent.change(screen.getByRole('textbox', { name: en.insight.ask.label }), {
      target: { value: 'How is the trend?' },
    });
    fireEvent.click(screen.getByRole('button', { name: en.insight.ask.send }));
    await screen.findByText('Private answer.');

    session.user = undefined;
    session.isAuthenticated = false;
    view.again();
    expect(screen.queryByText(/test\/chat/)).not.toBeInTheDocument();
    expect(screen.queryByText('Private answer.')).not.toBeInTheDocument();
  });

  it('does not upload when the reading has its picture already or was not kept', async () => {
    const fetchMock = routed({ savedId: 's1', hasChart: true });
    await analyzeOnce();
    expect(fetchMock.mock.calls.some((c) => c[1]?.method === 'PUT')).toBe(false);
  });

  it('shows the reading with a quiet note when the chart could not be captured', async () => {
    capture.mockResolvedValue(null);
    const fetchMock = routed({ savedId: 's1', hasChart: false });
    await analyzeOnce();
    expect(await screen.findByText(en.insight.reading.chartNotSaved)).toBeInTheDocument();
    expect(fetchMock.mock.calls.some((c) => c[1]?.method === 'PUT')).toBe(false);
  });

  it('shows the reading with the same note when the upload fails', async () => {
    routed({ savedId: 's1', hasChart: false }, 500);
    await analyzeOnce();
    expect(await screen.findByText(en.insight.reading.chartNotSaved)).toBeInTheDocument();
    expect(screen.getByText(/The close is 2.8% above SMA20/)).toBeInTheDocument();
  });

  it('says so when a re-run returns the same reading', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(200, snapshot))
      .mockImplementation(async () => json(200, analysis));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    await screen.findByText(/The close is 2.8% above SMA20/);
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.again }));
    expect(await screen.findByRole('status')).toHaveTextContent('it was not analyzed again');
    expect(screen.getByText(/The close is 2.8% above SMA20/)).toBeInTheDocument();
  });

  it('keeps the labeled reading when the style changes, and replaces it on a re-run', async () => {
    const next = {
      ...analysis,
      style: 'cyclical',
      margin: false,
      generatedAt: '2026-12-12T09:00:00Z',
      text: 'Overview\nA new one.',
    };
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(200, snapshot))
      .mockResolvedValueOnce(json(200, { ...analysis, margin: false }))
      .mockResolvedValueOnce(json(200, next));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.styles.swing.label }));
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    await screen.findByText(/The close is 2.8% above SMA20/);
    fireEvent.click(screen.getByRole('button', { name: en.insight.styles.cyclical.label }));
    expect(screen.getByText(/The close is 2.8% above SMA20/)).toBeInTheDocument();
    expect(screen.getByText(new RegExp(en.insight.reading.otherChoice))).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.again }));
    expect(await screen.findByText(/A new one/)).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    const [, init] = fetchMock.mock.calls[2] as [string, RequestInit];
    expect(JSON.parse(init.body as string)).toMatchObject({ style: 'cyclical' });
  });

  it('answers a question next to the disclaimer, and says when parts were removed', async () => {
    const answer = {
      symbol: 'FPT',
      question: 'How is the trend?',
      answer: 'The close is 2.8% above SMA20.\n<b>Not HTML</b>',
      model: 'test/chat',
      generatedAt: '2026-12-12T08:00:00Z',
      data: { state: 'closed', sessionDate: '2026-12-11' },
      droppedParts: 2,
    };
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(200, snapshot))
      .mockResolvedValueOnce(json(200, answer));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    await screen.findByText('47.60');
    const send = screen.getByRole('button', { name: en.insight.ask.send });
    expect(send).toBeDisabled(); // nothing typed yet
    const box = screen.getByRole('textbox', { name: en.insight.ask.label });
    fireEvent.change(box, { target: { value: '  How is the trend?  ' } });
    fireEvent.click(send);

    expect(await screen.findByText(/<b>Not HTML<\/b>/)).toBeInTheDocument(); // plain text
    expect(screen.getByText('How is the trend?')).toBeInTheDocument();
    expect(screen.getByText(/2 points from the AI removed/)).toBeInTheDocument();
    expect(box).toHaveValue('');
    const [url, init] = fetchMock.mock.calls[1] as [string, RequestInit];
    expect(url).toContain('/insight/FPT/ask');
    expect(JSON.parse(init.body as string)).toEqual({ question: 'How is the trend?', locale: 'en' });
  });

  it('asks visitors to sign in before they can ask', async () => {
    session.isAuthenticated = false;
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, snapshot)));
    renderView();
    expect(await screen.findByText(en.insight.ask.loginRequired)).toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: en.insight.ask.label })).not.toBeInTheDocument();
  });

  it('tells a blocked answer apart from a model failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(json(200, snapshot))
        .mockResolvedValueOnce(json(502, { error: { code: 'advice_blocked', message: 'x' } })),
    );
    renderView();
    await screen.findByText('47.60');
    fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
    expect(await screen.findByText(en.insight.errors.advice_blocked)).toBeInTheDocument();
  });

  it('asks guests to sign in instead of offering the AI reading', async () => {
    session.isAuthenticated = false;
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, snapshot)));
    renderView();
    await screen.findByText('47.60');
    expect(screen.getByText(en.insight.reading.loginRequired)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: en.insight.reading.run })).not.toBeInTheDocument();
  });

  it('explains a symbol with no data and points to the stock page', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(404, { error: { code: 'no_data', message: 'x' } })),
    );
    renderView();
    expect(await screen.findByText(en.insight.errors.no_data)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole('link')).toHaveAttribute('href', '/stocks/FPT'));
  });
});

describe('InsightView data notice', () => {
  it('warns with the last bar date when the data is stale, and stays quiet when it is closed', async () => {
    const stale = { ...snapshot, data: { state: 'stale', sessionDate: '2026-12-17' } };
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, stale)));
    renderView();
    expect(await screen.findByRole('status')).toHaveTextContent(/last updated on/);
  });

  it('shows no notice when the last bar is final', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, snapshot)));
    renderView();
    await screen.findByText('47.60');
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});

describe('InsightView waiting for data', () => {
  it('shows the table after a no_data answer once the retry poll succeeds, without user action', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      const fetchMock = vi
        .fn()
        .mockResolvedValueOnce(json(404, { error: { code: 'no_data', message: 'x' } }))
        .mockResolvedValue(json(200, snapshot));
      vi.stubGlobal('fetch', fetchMock);
      renderView();
      expect(await screen.findByText(en.insight.errors.no_data)).toBeInTheDocument();

      await act(async () => {
        await vi.advanceTimersByTimeAsync(5_000);
      });
      expect(await screen.findByText('47.60')).toBeInTheDocument();
      expect(fetchMock).toHaveBeenCalledTimes(2);
    } finally {
      vi.useRealTimers();
    }
  });
});

describe('InsightView criteria and reading numbers', () => {
  it('grades the chosen style by fixed rules before any AI call, with the numbers behind each check', async () => {
    const fetchMock = vi.fn().mockResolvedValue(json(200, snapshot));
    vi.stubGlobal('fetch', fetchMock);
    renderView();
    await screen.findByText('47.60');
    expect(screen.getByText('Criteria of the Long-term style')).toBeInTheDocument();
    expect(screen.getByText('Not met')).toBeInTheDocument();
    expect(screen.getByText(/Close 47\.60 above SMA200 61\.31/)).toBeInTheDocument();
    expect(screen.getByText(/Graded by fixed rules/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: en.insight.styles.swing.label }));
    expect(screen.getByText('Criteria of the Swing style')).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1); // switching style needs no call
  });

  it('freezes the numbers of the reading while the table moves, and tells when they changed a lot', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      const moved = { ...snapshot, technical: { ...tech, lastClose: 52 } }; // +9% on the close
      const fetchMock = vi
        .fn()
        .mockResolvedValueOnce(json(200, snapshot))
        .mockResolvedValueOnce(json(200, analysis))
        .mockResolvedValue(json(200, moved));
      vi.stubGlobal('fetch', fetchMock);
      renderView();
      await screen.findByText('47.60');
      fireEvent.click(screen.getByRole('button', { name: en.insight.reading.run }));
      await screen.findByText(/The close is 2.8% above SMA20/);
      expect(screen.getByText(/^Analyzed at /)).toBeInTheDocument();
      expect(screen.getByText(en.insight.reading.numbersTitle)).toBeInTheDocument();
      expect(screen.queryByText(en.insight.reading.outdated)).not.toBeInTheDocument();

      await act(async () => {
        await vi.advanceTimersByTimeAsync(60_000); // the live snapshot refetches on its own
      });
      expect(await screen.findByText('52.00')).toBeInTheDocument(); // the table moved
      expect(screen.getByText(en.insight.reading.outdated)).toBeInTheDocument();
      expect(screen.getByText('47.60')).toBeInTheDocument(); // the numbers of the reading did not
      expect(fetchMock.mock.calls.filter(([u]) => String(u).endsWith('/analysis'))).toHaveLength(1); // no automatic AI call
    } finally {
      vi.useRealTimers();
    }
  });
});
