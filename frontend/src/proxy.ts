import createIntlMiddleware from 'next-intl/middleware';
import { NextResponse, type NextRequest } from 'next/server';
import { REFRESH_COOKIE_NAME } from './config/env';
import { routing } from './i18n/routing';

const intl = createIntlMiddleware(routing);

/** Routes that need a signed-in user (BUSINESS.md: guests may still view the board). */
const PROTECTED = ['/watchlist', '/news', '/alerts', '/journal', '/paper', '/account', '/admin'];

function stripLocale(pathname: string): { locale: string; rest: string } {
  const [, maybeLocale, ...rest] = pathname.split('/');
  if ((routing.locales as readonly string[]).includes(maybeLocale)) {
    return { locale: maybeLocale, rest: '/' + rest.join('/') };
  }
  return { locale: routing.defaultLocale, rest: pathname };
}

/**
 * Locale detection (next-intl) plus an optimistic auth check: without a refresh cookie, protected
 * routes redirect to login. The backend still checks every request; the admin role is checked there.
 */
export default function proxy(req: NextRequest) {
  const { locale, rest } = stripLocale(req.nextUrl.pathname);
  const needsAuth = PROTECTED.some((p) => rest === p || rest.startsWith(`${p}/`));
  if (needsAuth && !req.cookies.has(REFRESH_COOKIE_NAME)) {
    const url = req.nextUrl.clone();
    url.pathname = `/${locale}/login`;
    url.search = `?next=${encodeURIComponent(rest + req.nextUrl.search)}`;
    return NextResponse.redirect(url);
  }
  return intl(req);
}

export const config = {
  // Everything except API calls, Next internals and files with an extension.
  matcher: '/((?!api|_next|_vercel|.*\\..*).*)',
};
