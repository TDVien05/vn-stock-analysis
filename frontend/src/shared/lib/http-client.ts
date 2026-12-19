import type { z } from 'zod';
import { API_BASE_PATH } from '@/config/env';

/** Error returned by the backend (`{ error: { code, message } }`) or by the network. */
export class ApiError extends Error {
  constructor(
    public readonly status: number,
    public readonly code: string,
    message: string,
    /** The whole JSON answer, for errors that carry more than a code. */
    public readonly body?: unknown,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

/** Status 0 means the request never got a response (offline, DNS, CORS...). */
export const NETWORK_ERROR_CODE = 'network';

/**
 * How the http client reaches the auth session without importing the auth feature.
 * The auth feature registers itself once at startup.
 */
export interface AuthBridge {
  getAccessToken(): string | null;
  /** Refreshes the session once and returns the new access token, or null when signed out. */
  refresh(): Promise<string | null>;
}

let authBridge: AuthBridge | null = null;

export function registerAuthBridge(bridge: AuthBridge | null): void {
  authBridge = bridge;
}

export interface RequestOptions<T> {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  /** A JSON-able value, or FormData / a File for uploads (the browser then sets the content type). */
  body?: unknown;
  /** Zod schema that validates the JSON response. Omit for empty responses. */
  schema?: z.ZodType<T>;
  /** Attach the access token. Default true. */
  auth?: boolean;
  /** On 401, refresh once and retry. Default follows `auth`. */
  retryOn401?: boolean;
  signal?: AbortSignal;
}

/** The single entry point for REST calls (CLAUDE.md: every request goes through here). */
export async function apiFetch<T = void>(path: string, opts: RequestOptions<T> = {}): Promise<T> {
  const { auth = true, retryOn401 = auth } = opts;
  let res = await send(path, opts, auth ? authBridge?.getAccessToken() : null);

  if (res.status === 401 && retryOn401 && authBridge) {
    const fresh = await authBridge.refresh();
    if (fresh) res = await send(path, opts, fresh);
  }

  if (!res.ok) throw await toApiError(res);
  if (!opts.schema || res.status === 204) return undefined as T;

  const json: unknown = await res.json();
  const parsed = opts.schema.safeParse(json);
  if (!parsed.success) throw new ApiError(res.status, 'invalid_response', parsed.error.message);
  return parsed.data;
}

/** GET of a private file (e.g. an image) with the same auth and refresh rules as apiFetch. */
export async function apiBlob(path: string, signal?: AbortSignal): Promise<Blob> {
  let res = await send(path, { signal }, authBridge?.getAccessToken());
  if (res.status === 401 && authBridge) {
    const fresh = await authBridge.refresh();
    if (fresh) res = await send(path, { signal }, fresh);
  }
  if (!res.ok) throw await toApiError(res);
  return res.blob();
}

async function send<T>(
  path: string,
  opts: RequestOptions<T>,
  token: string | null | undefined,
): Promise<Response> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  const isRaw = opts.body instanceof FormData || opts.body instanceof Blob;
  if (opts.body !== undefined && !isRaw) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = `Bearer ${token}`;
  try {
    return await fetch(`${API_BASE_PATH}${path}`, {
      method: opts.method ?? 'GET',
      headers,
      body: opts.body === undefined ? undefined : isRaw ? (opts.body as FormData | Blob) : JSON.stringify(opts.body),
      credentials: 'same-origin',
      cache: 'no-store',
      signal: opts.signal,
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err;
    throw new ApiError(0, NETWORK_ERROR_CODE, 'network error');
  }
}

async function toApiError(res: Response): Promise<ApiError> {
  try {
    const body = (await res.json()) as { error?: { code?: string; message?: string } };
    if (body.error?.code) return new ApiError(res.status, body.error.code, body.error.message ?? '', body);
  } catch {
    // not JSON (e.g. proxy error page)
  }
  return new ApiError(res.status, res.status >= 500 ? 'internal_error' : 'unknown', res.statusText);
}
