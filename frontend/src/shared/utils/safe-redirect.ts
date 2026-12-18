/** Returns `path` only when it is a same-site relative path; otherwise the fallback. Blocks open redirects. */
export function safeRedirectPath(path: string | null | undefined, fallback = '/'): string {
  if (!path || !path.startsWith('/') || path.startsWith('//') || path.startsWith('/\\')) return fallback;
  return path;
}
