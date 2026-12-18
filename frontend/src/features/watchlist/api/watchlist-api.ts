import { apiFetch } from '@/shared/lib/http-client';
import { watchlistSchema, watchlistsResponseSchema, type Watchlist } from '../types';

// Watchlists belong to the signed-in user: every call carries the access token.

export async function getWatchlists(signal?: AbortSignal): Promise<Watchlist[]> {
  const r = await apiFetch('/watchlists', { schema: watchlistsResponseSchema, signal });
  return r.watchlists;
}

export function createWatchlist(name: string): Promise<Watchlist> {
  return apiFetch('/watchlists', { method: 'POST', body: { name }, schema: watchlistSchema });
}

export function renameWatchlist(id: string, name: string): Promise<Watchlist> {
  return apiFetch(`/watchlists/${encodeURIComponent(id)}`, { method: 'PATCH', body: { name }, schema: watchlistSchema });
}

export function deleteWatchlist(id: string): Promise<void> {
  return apiFetch(`/watchlists/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

export function addSymbol(id: string, symbol: string): Promise<Watchlist> {
  return apiFetch(`/watchlists/${encodeURIComponent(id)}/symbols/${encodeURIComponent(symbol)}`, {
    method: 'PUT',
    schema: watchlistSchema,
  });
}

export function removeSymbol(id: string, symbol: string): Promise<Watchlist> {
  return apiFetch(`/watchlists/${encodeURIComponent(id)}/symbols/${encodeURIComponent(symbol)}`, {
    method: 'DELETE',
    schema: watchlistSchema,
  });
}
