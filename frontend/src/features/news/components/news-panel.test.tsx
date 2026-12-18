import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { NewsPanel } from './news-panel';

const session = vi.hoisted(() => ({ value: { isAuthenticated: true, status: 'authenticated', user: null } }));
vi.mock('@/features/auth', () => ({ useSession: () => session.value }));

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const article = {
  url: 'https://cafef.vn/niem-vui-cua-fpt.chn',
  title: 'Niềm vui của FPT',
  snippet: 'Cổ phiếu FPT tăng gần 3%.',
  source: 'CafeF',
  publishedAt: '2026-12-08T10:52:00Z',
};
const digest = {
  symbol: 'FPT',
  fetchedAt: '2026-12-13T09:00:00Z',
  articles: [article, { ...article, url: 'https://cafef.vn/fpt.html', title: 'Tin về FPT', publishedAt: null, dateText: '2 giờ trước' }],
};

function renderPanel() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <NextIntlClientProvider locale="en" messages={en}>
        <NewsPanel symbol="FPT" />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  session.value = { isAuthenticated: true, status: 'authenticated', user: null };
});
afterEach(() => vi.unstubAllGlobals());

describe('NewsPanel', () => {
  it('asks guests to sign in and does not search', () => {
    session.value = { isAuthenticated: false, status: 'anonymous', user: null };
    const fetch = vi.fn();
    vi.stubGlobal('fetch', fetch);
    renderPanel();
    expect(screen.getByText(en.news.loginRequired)).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('lists articles as safe external links with their source and date', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, digest)));
    renderPanel();
    const link = await screen.findByRole('link', { name: 'Niềm vui của FPT' });
    expect(link).toHaveAttribute('href', article.url);
    expect(link).toHaveAttribute('target', '_blank');
    expect(link.getAttribute('rel')).toContain('noopener');
    expect(screen.getByText('2 giờ trước')).toBeInTheDocument();
    // The AI disclaimer is there before any summary is asked for.
    expect(screen.getByText(en.common.aiDisclaimer)).toBeInTheDocument();
  });

  it('summarizes on request, with the cited sources and the disclaimer', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(json(200, digest))
      .mockResolvedValueOnce(
        json(200, {
          symbol: 'FPT',
          locale: 'en',
          text: 'Key news\n- FPT shares rose almost 3% [1]',
          model: 'test/model',
          generatedAt: '2026-12-13T09:01:00Z',
          sources: [article],
        }),
      );
    vi.stubGlobal('fetch', fetch);
    renderPanel();
    fireEvent.click(await screen.findByRole('button', { name: en.news.summary.run }));
    expect(await screen.findByText(/FPT shares rose almost 3%/)).toBeInTheDocument();
    expect(screen.getByText('[1]')).toBeInTheDocument();
    expect(screen.getByText(en.common.aiDisclaimer)).toBeInTheDocument();
    const [url, init] = fetch.mock.calls[1];
    expect(String(url)).toContain('/news/FPT/summary');
    expect(JSON.parse(init.body)).toEqual({ locale: 'en' });
  });

  it('explains a backend error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(503, { error: { code: 'news_not_configured', message: 'x' } })),
    );
    renderPanel();
    expect(await screen.findByText(en.news.errors.news_not_configured)).toBeInTheDocument();
  });

  it('rejects a response with a non-http link', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(200, { ...digest, articles: [{ ...article, url: 'javascript:alert(1)' }] })),
    );
    renderPanel();
    expect(await screen.findByText(en.news.errors.generic)).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });
});
