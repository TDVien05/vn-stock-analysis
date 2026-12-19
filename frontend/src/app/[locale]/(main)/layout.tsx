import { CandlestickChart } from 'lucide-react';
import { getTranslations } from 'next-intl/server';
import { Suspense, type ReactNode } from 'react';
import { NotificationBell } from '@/features/alerts';
import { AccountMenu } from '@/features/auth';
import { MobileNav, Sidebar } from '@/features/dashboard';
import { Link } from '@/i18n/navigation';
import { ThemeToggle } from '@/shared/components/theme-toggle';

/** App shell: fixed sidebar (brand, nav, account) on desktop; a slim top bar on mobile. */
export default async function MainLayout({ children }: { children: ReactNode }) {
  const t = await getTranslations('common');
  const tNav = await getTranslations('nav');

  const brand = (
    <Link href="/dashboard" className="inline-flex min-w-0 items-center gap-2 text-sm font-semibold tracking-[-0.01em]">
      <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-primary text-primary-text">
        <CandlestickChart aria-hidden className="size-4" />
      </span>
      <span className="truncate">{t('appName')}</span>
    </Link>
  );

  return (
    <div className="min-h-dvh bg-surface-2 dark:bg-bg md:grid md:grid-cols-[15rem_1fr]">
      <aside className="hidden border-r border-hairline bg-surface md:sticky md:top-0 md:flex md:h-dvh md:flex-col">
        <div className="flex h-14 items-center px-6">{brand}</div>
        <div className="flex-1 overflow-y-auto">
          <Sidebar />
        </div>
        <section
          aria-label={tNav('account')}
          className="flex items-center gap-1 border-t border-hairline p-2"
        >
          <div className="min-w-0 flex-1">
            <Suspense>
              <AccountMenu />
            </Suspense>
          </div>
          <NotificationBell />
          <ThemeToggle />
        </section>
      </aside>

      <div className="min-w-0">
        <header className="glass sticky top-0 z-10 flex h-14 items-center justify-between border-b border-hairline px-4 md:hidden">
          <div className="flex min-w-0 items-center gap-1">
            <MobileNav />
            {brand}
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <NotificationBell />
            <ThemeToggle />
            <Suspense>
              <AccountMenu compact />
            </Suspense>
          </div>
        </header>
        <main className="mx-auto max-w-[1400px] p-4 md:p-6">{children}</main>
      </div>
    </div>
  );
}
