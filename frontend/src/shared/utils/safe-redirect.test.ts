import { describe, expect, it } from 'vitest';
import { safeRedirectPath } from './safe-redirect';

describe('safeRedirectPath', () => {
  it('keeps relative paths', () => expect(safeRedirectPath('/journal?x=1')).toBe('/journal?x=1'));
  it.each([null, '', 'https://evil.com', '//evil.com', '/\\evil.com'])('rejects %s', (p) =>
    expect(safeRedirectPath(p)).toBe('/'),
  );
});
