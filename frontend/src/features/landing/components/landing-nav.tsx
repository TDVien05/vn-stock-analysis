'use client';

import { CandlestickChart } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Suspense } from 'react';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { LocaleSwitcher } from '@/shared/components/locale-switcher';
import { cn } from '@/shared/utils/cn';
import { linkButton } from './section';

export const NAV_SECTIONS = ['features', 'how', 'faq'] as const;

export function LandingNav() {
  const t = useTranslations('landing');
  const tc = useTranslations('common');
  const { isAuthenticated } = useSession();

  return (
    <header className="sticky top-0 z-40 bg-glass backdrop-blur-md">
      <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
        <nav
          aria-label={t('nav.label')}
          className="flex h-16 items-center justify-between gap-3 border-b border-hairline"
        >
          <div className="flex min-w-0 items-center gap-6 lg:gap-8">
            <Link
              href="/"
              className="inline-flex min-w-0 items-center gap-2 text-sm font-semibold tracking-[-0.02em] text-text focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-focus"
            >
              <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-primary text-primary-text">
                <CandlestickChart aria-hidden className="size-4" />
              </span>
              <span className="truncate">{tc('appName')}</span>
            </Link>

            <ul className="hidden items-center gap-1 text-[13px] font-normal whitespace-nowrap text-text-muted md:flex lg:gap-2">
              {NAV_SECTIONS.map((id) => (
                <li key={id}>
                  <a
                    href={`#${id}`}
                    className="inline-flex h-9 items-center rounded-lg px-2.5 transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
                  >
                    {t(`nav.${id}`)}
                  </a>
                </li>
              ))}
            </ul>
          </div>

          <div className="flex shrink-0 items-center gap-2">
            {/* The switcher reads search params; Suspense keeps the page statically rendered. */}
            <Suspense>
              <LocaleSwitcher />
            </Suspense>

            {isAuthenticated ? (
              <Link href="/dashboard" className={cn(linkButton.base, linkButton.sm, linkButton.primary, 'whitespace-nowrap')}>
                {t('cta.openApp')}
              </Link>
            ) : (
              <>
                <Link
                  href="/login"
                  className="hidden h-9 items-center rounded-lg px-3 text-[13px] font-medium whitespace-nowrap text-text-muted transition-colors hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus sm:inline-flex"
                >
                  {t('cta.signIn')}
                </Link>
                <Link href="/dashboard" className={cn(linkButton.base, linkButton.sm, linkButton.primary, 'whitespace-nowrap')}>
                  {t('cta.start')}
                </Link>
              </>
            )}
          </div>
        </nav>
      </div>
    </header>
  );
}
