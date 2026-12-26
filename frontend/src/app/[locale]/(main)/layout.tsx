import { CandlestickChart } from 'lucide-react';
import { cookies } from 'next/headers';
import { getTranslations } from 'next-intl/server';
import { Suspense, type ReactNode } from 'react';
import { NotificationBell } from '@/features/alerts';
import { AccountMenu } from '@/features/auth';
import { MobileNav, SIDEBAR_COOKIE, SidebarShell } from '@/features/dashboard';
import { Link } from '@/i18n/navigation';
import { ThemeToggle } from '@/shared/components/theme-toggle';

/** App shell: fixed sidebar (brand, nav, account) on desktop that folds to icons; a slim top bar on mobile. */
export default async function MainLayout({ children }: { children: ReactNode }) {
  const t = await getTranslations('common');

  const brand = (
    <Link href="/dashboard" className="inline-flex min-w-0 items-center gap-2 text-sm font-semibold tracking-[-0.01em]">
      <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-primary text-primary-text">
        <CandlestickChart aria-hidden className="size-4" />
      </span>
      <span className="truncate group-data-[collapsed=true]/sidebar:sr-only">{t('appName')}</span>
    </Link>
  );

  const collapsed = (await cookies()).get(SIDEBAR_COOKIE)?.value === '1';
  const tools = (
    <>
      <NotificationBell />
      <ThemeToggle />
    </>
  );

  return (
    <>
      <a
        href="#main"
        className="fixed left-4 top-4 z-50 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus not-focus:sr-only"
      >
        {t('skipToContent')}
      </a>
      <SidebarShell
        initialCollapsed={collapsed}
        brand={brand}
        account={
          <Suspense>
            <AccountMenu />
          </Suspense>
        }
        accountCompact={
          <Suspense>
            <AccountMenu compact side="top" />
          </Suspense>
        }
        tools={tools}
      >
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
          <main id="main" tabIndex={-1} className="mx-auto max-w-[1400px] scroll-mt-14 p-4 outline-none md:p-6">{children}</main>
        </div>
      </SidebarShell>
    </>
  );
}
