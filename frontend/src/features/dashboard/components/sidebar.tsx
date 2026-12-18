'use client';

import {
  BellRing,
  BookOpen,
  Gamepad2,
  CandlestickChart,
  Eye,
  Filter,
  LayoutDashboard,
  LineChart,
  Newspaper,
  Search,
  type LucideIcon,
} from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link, usePathname } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';

type Item = { key: string; href: string; icon: LucideIcon; ready: boolean };

// `ready: false` routes are not built yet: shown muted and not clickable.
const PLATFORM: Item[] = [
  { key: 'dashboard', href: '/dashboard', icon: LayoutDashboard, ready: true },
  { key: 'stocks', href: '/stocks', icon: CandlestickChart, ready: true },
  { key: 'analysis', href: '/analysis', icon: LineChart, ready: true },
  { key: 'news', href: '/news', icon: Newspaper, ready: true },
  { key: 'watchlist', href: '/watchlist', icon: Eye, ready: true },
  { key: 'alerts', href: '/alerts', icon: BellRing, ready: false },
  { key: 'screener', href: '/screener', icon: Filter, ready: false },
  { key: 'journal', href: '/journal', icon: BookOpen, ready: true },
  { key: 'paper', href: '/paper', icon: Gamepad2, ready: true },
];

function NavGroup({ label, items }: { label: string; items: Item[] }) {
  const t = useTranslations('nav');
  const pathname = usePathname();
  return (
    <div>
      <p className="px-3 pb-1.5 font-mono text-[11px] font-medium tracking-[0.05em] text-text-muted uppercase">{label}</p>
      <ul className="space-y-0.5">
        {items.map(({ key, href, icon: Icon, ready }) => {
          const active = pathname === href || pathname.startsWith(`${href}/`);
          const cls = 'flex h-8 items-center gap-2.5 rounded-lg px-3 text-sm';
          return (
            <li key={key}>
              {ready ? (
                <Link
                  href={href}
                  aria-current={active ? 'page' : undefined}
                  className={cn(
                    cls,
                    'transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-focus',
                    active
                      ? 'bg-fill font-semibold text-text'
                      : 'text-text-muted hover:bg-fill hover:text-text',
                  )}
                >
                  <Icon aria-hidden className={cn('size-4', active && 'text-text')} />
                  {t(key)}
                </Link>
              ) : (
                <span className={cn(cls, 'cursor-not-allowed text-text-muted/50')} title={t('soon')}>
                  <Icon aria-hidden className="size-4" />
                  {t(key)}
                </span>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function Sidebar() {
  const t = useTranslations('nav');
  return (
    <nav aria-label={t('label')} className="flex flex-col gap-6 p-3">
      <label className="relative block">
        <span className="sr-only">{t('search')}</span>
        <Search
          aria-hidden
          className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-text-muted"
        />
        <input
          type="search"
          disabled
          placeholder={t('search')}
          className="h-9 w-full rounded-lg border border-hairline bg-surface-2 pl-9 pr-12 text-sm placeholder:text-text-muted disabled:cursor-not-allowed"
        />
        <kbd
          aria-hidden
          className="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 rounded border border-hairline bg-surface-2 px-1.5 text-[10px] text-text-muted"
        >
          ⌘K
        </kbd>
      </label>
      <NavGroup label={t('platform')} items={PLATFORM} />
    </nav>
  );
}
