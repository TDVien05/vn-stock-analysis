import { CandlestickChart } from 'lucide-react';
import { getTranslations } from 'next-intl/server';
import type { ReactNode } from 'react';
import { Link } from '@/i18n/navigation';
import { LocaleSwitcher } from '@/shared/components/locale-switcher';
import { ThemeToggle } from '@/shared/components/theme-toggle';

export default async function AuthLayout({ children }: { children: ReactNode }) {
  const t = await getTranslations('common');
  return (
    <div className="flex min-h-dvh flex-col bg-surface-2 dark:bg-bg">
      <header className="flex items-center justify-between px-6 py-4">
        <Link href="/dashboard" className="inline-flex items-center gap-2 whitespace-nowrap text-sm font-semibold tracking-[-0.01em] text-text">
          <CandlestickChart aria-hidden className="size-5 shrink-0" />
          {t('appName')}
        </Link>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <LocaleSwitcher />
        </div>
      </header>
      <main className="flex flex-1 items-center justify-center px-4 pb-16">{children}</main>
    </div>
  );
}
