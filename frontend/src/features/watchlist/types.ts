import { z } from 'zod';

// Shapes of the /watchlists API.

export const watchlistSchema = z.object({
  id: z.string(),
  name: z.string(),
  symbols: z.array(z.object({ symbol: z.string(), addedAt: z.string() })),
  createdAt: z.string(),
});
export type Watchlist = z.infer<typeof watchlistSchema>;

export const watchlistsResponseSchema = z.object({ watchlists: z.array(watchlistSchema) });
