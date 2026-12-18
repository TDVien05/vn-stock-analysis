/** Default rates the form fills in; the user edits them to match their broker. */
export const FEE_RATE = 0.0015;
export const SELL_TAX_RATE = 0.001;

export function defaultCharges(side: 'buy' | 'sell', price: number, quantity: number) {
  const value = price * quantity;
  return {
    fee: Math.round(value * FEE_RATE),
    tax: side === 'sell' ? Math.round(value * SELL_TAX_RATE) : 0,
  };
}

/**
 * Whole VND or shares: "47600", "47.600" and "47,600" are the same. A separator must group three digits,
 * so "47.6" (the board's thousands) is refused instead of being read as 476.
 */
export function parseWhole(text: string): number | null {
  const s = text.replace(/\s/g, '');
  if (!/^(\d{1,15}|\d{1,3}([.,]\d{3}){1,4})$/.test(s)) return null;
  return Number(s.replace(/[.,]/g, ''));
}
