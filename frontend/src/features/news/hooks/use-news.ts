'use client';

import { useMutation, useQuery } from '@tanstack/react-query';
import { useLocale } from 'next-intl';
import { ApiError } from '@/shared/lib/http-client';
import { getNews, summarizeNews } from '../api/news-api';

/** The article list, once the user is signed in. The backend caches it, so a stale time of minutes is enough. */
export function useNews(symbol: string, enabled: boolean) {
  return useQuery({
    queryKey: ['news', symbol],
    queryFn: ({ signal }) => getNews(symbol, signal),
    enabled,
    staleTime: 10 * 60_000,
    // An API answer (unknown symbol, not configured, quota, busy) will not change by retrying at once;
    // only a network failure is tried once more.
    retry: (count, e) => !(e instanceof ApiError) && count < 1,
  });
}

/** The AI summary is asked for on demand: it costs money, so it never runs on page load. */
export function useNewsSummary(symbol: string) {
  const locale = useLocale();
  return useMutation({ mutationFn: () => summarizeNews(symbol, locale) });
}
