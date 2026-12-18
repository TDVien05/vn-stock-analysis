import { z } from 'zod';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, apiFetch, registerAuthBridge } from './http-client';

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

afterEach(() => {
  registerAuthBridge(null);
  vi.unstubAllGlobals();
});

describe('apiFetch', () => {
  it('attaches the access token and validates the response', async () => {
    const fetchMock = vi.fn().mockResolvedValue(json(200, { ok: true }));
    vi.stubGlobal('fetch', fetchMock);
    registerAuthBridge({ getAccessToken: () => 'at-1', refresh: vi.fn() });

    const res = await apiFetch('/x', { schema: z.object({ ok: z.boolean() }) });

    expect(res).toEqual({ ok: true });
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/x');
    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBe('Bearer at-1');
  });

  it('refreshes once on 401 and retries with the new token', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(401, { error: { code: 'unauthorized', message: '' } }))
      .mockResolvedValueOnce(json(200, { ok: true }));
    vi.stubGlobal('fetch', fetchMock);
    const refresh = vi.fn().mockResolvedValue('at-2');
    registerAuthBridge({ getAccessToken: () => 'at-1', refresh });

    await apiFetch('/x', { schema: z.object({ ok: z.boolean() }) });

    expect(refresh).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[1][1].headers.Authorization).toBe('Bearer at-2');
  });

  it('does not refresh for unauthenticated calls such as login', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(401, { error: { code: 'invalid_credentials', message: '' } })),
    );
    const refresh = vi.fn();
    registerAuthBridge({ getAccessToken: () => null, refresh });

    await expect(apiFetch('/auth/login', { method: 'POST', body: {}, auth: false })).rejects.toMatchObject({
      status: 401,
      code: 'invalid_credentials',
    });
    expect(refresh).not.toHaveBeenCalled();
  });

  it('sends FormData as is, without a JSON content type, and resends it after a refresh', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json(401, { error: { code: 'unauthorized', message: '' } }))
      .mockResolvedValueOnce(json(200, { ok: true }));
    vi.stubGlobal('fetch', fetchMock);
    registerAuthBridge({ getAccessToken: () => 'at-1', refresh: vi.fn().mockResolvedValue('at-2') });
    const form = new FormData();
    form.set('symbol', 'FPT');

    await apiFetch('/up', { method: 'POST', body: form, schema: z.object({ ok: z.boolean() }) });

    for (const call of fetchMock.mock.calls) {
      expect(call[1].body).toBe(form);
      // The browser must set multipart/form-data with its boundary itself.
      expect(call[1].headers['Content-Type']).toBeUndefined();
    }
  });

  it('maps a failed fetch to a network ApiError', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
    const err = await apiFetch('/x').catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).code).toBe('network');
  });
});
