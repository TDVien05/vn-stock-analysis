import { describe, expect, it } from 'vitest';
import en from './messages/en.json';
import vi from './messages/vi.json';

/** [dotted path, text] for every leaf message. */
function leaves(node: unknown, prefix = ''): [string, string][] {
  if (typeof node !== 'object' || node === null) return [[prefix, String(node)]];
  return Object.entries(node).flatMap(([k, v]) => leaves(v, prefix ? `${prefix}.${k}` : k));
}

describe('message catalogues', () => {
  it('have exactly the same keys in vi and en', () => {
    const keys = (m: unknown) => leaves(m).map(([path]) => path).sort();
    expect(keys(en)).toEqual(keys(vi));
  });

  it('keep operator-only words out of messages outside the admin namespaces', () => {
    const banned = /MARKET_SYMBOLS|\.env|LLM_MODEL_CHAT|\bworker\b/i;
    for (const messages of [vi, en]) {
      const publicLeaves = Object.entries(messages)
        .filter(([ns]) => !ns.startsWith('admin'))
        .flatMap(([ns, v]) => leaves(v, ns));
      expect(publicLeaves.filter(([, text]) => banned.test(text))).toEqual([]);
    }
  });
});
