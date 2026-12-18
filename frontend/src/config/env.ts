/** Base path of the backend REST API. Next.js rewrites /api/* to the Go backend. */
export const API_BASE_PATH = '/api/v1';

/** Name of the httpOnly refresh-token cookie set by the backend. JS cannot read its value. */
export const REFRESH_COOKIE_NAME = 'refresh_token';
