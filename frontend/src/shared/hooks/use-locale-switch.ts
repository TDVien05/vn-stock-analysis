'use client';

import { useLocale } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import { useTransition } from 'react';
import { usePathname, useRouter } from '@/i18n/navigation';
import { routing, type Locale } from '@/i18n/routing';

/** Current locale plus a function that reloads the same page in another locale (query kept). */
export function useLocaleSwitch() {
  const locale = useLocale() as Locale;
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const [pending, startTransition] = useTransition();

  const switchTo = (next: Locale) => {
    if (next === locale) return;
    const query = searchParams.toString();
    startTransition(() => router.replace(query ? `${pathname}?${query}` : pathname, { locale: next }));
  };

  return { locale, locales: routing.locales, switchTo, pending };
}
