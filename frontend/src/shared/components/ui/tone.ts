/**
 * What a colour says outside of prices (DESIGN.md A3). One mapping for the whole app; the price colours stay
 * for prices and P/L. A tone never stands alone: a mark, an icon or a word next to it says the same.
 */
export type Tone = 'good' | 'warn' | 'bad' | 'ai' | 'muted';

export const TONE_TEXT: Record<Tone, string> = {
  good: 'text-tone-good',
  warn: 'text-warning',
  bad: 'text-tone-bad',
  ai: 'text-tone-ai',
  muted: 'text-text-muted',
};

/** The two sides of a trade: blue for buy, rust for sell. They tell the sides apart, they do not judge. */
export const SIDE_TEXT = { buy: 'text-tone-good', sell: 'text-tone-bad' } as const;
