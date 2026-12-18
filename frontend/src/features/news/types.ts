import { z } from 'zod';

/** Only absolute http(s) links: the URL goes straight into an href. */
const httpUrl = z.url({ protocol: /^https?$/ });

export const articleSchema = z.object({
  url: httpUrl,
  title: z.string(),
  snippet: z.string(),
  source: z.string(),
  /** Null when the search only gave a relative date; then dateText holds it ("2 giờ trước"). */
  publishedAt: z.string().nullable(),
  dateText: z.string().optional(),
});
export type Article = z.infer<typeof articleSchema>;

export const digestSchema = z.object({
  symbol: z.string(),
  fetchedAt: z.string(),
  articles: z.array(articleSchema),
});
export type Digest = z.infer<typeof digestSchema>;

export const summarySchema = z.object({
  symbol: z.string(),
  locale: z.string(),
  text: z.string(),
  model: z.string(),
  generatedAt: z.string(),
  /** The articles the text cites as [1], [2]... in this order. */
  sources: z.array(articleSchema),
});
export type Summary = z.infer<typeof summarySchema>;
