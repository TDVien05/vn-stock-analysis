'use client';

import {
  BellRing,
  BookOpen,
  Gamepad2,
  CandlestickChart,
  Eye,
  FileUp,
  Filter,
  LayoutDashboard,
  LineChart,
  Newspaper,
  type LucideIcon,
} from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { Link, usePathname } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';
import { QuickSearch } from './quick-search';

type Item = { key: string; href: string; icon: LucideIcon };

// Grouped by what the user is doing: reading the market, following symbols, their own trades.
const GROUPS: { label: string; items: Item[] }[] = [
  {
    label: 'groupMarket',
    items: [
      { key: 'dashboard', href: '/dashboard', icon: LayoutDashboard },
      { key: 'stocks', href: '/stocks', icon: CandlestickChart },
      { key: 'screener', href: '/screener', icon: Filter },
      { key: 'news', href: '/news', icon: Newspaper },
    ],
  },
  {
    label: 'groupFollow',
    items: [
      { key: 'analysis', href: '/analysis', icon: LineChart },
      { key: 'watchlist', href: '/watchlist', icon: Eye },
      { key: 'alerts', href: '/alerts', icon: BellRing },
    ],
  },
  {
    label: 'groupTrading',
    items: [
      { key: 'journal', href: '/journal', icon: BookOpen },
      { key: 'paper', href: '/paper', icon: Gamepad2 },
    ],
  },
];

// Shown to admins only; the API enforces the role.
const ADMIN: Item[] = [{ key: 'adminCompany', href: '/admin/company', icon: FileUp }];

function NavGroup({ label, items }: { label: string; items: Item[] }) {
  const t = useTranslations('nav');
  const pathname = usePathname();
  return (
    <div>
      <p className="px-3 pb-1.5 font-mono text-[11px] font-medium tracking-[0.05em] text-text-muted uppercase">{label}</p>
      <ul className="space-y-0.5">
        {items.map(({ key, href, icon: Icon }) => {
          const active = pathname === href || pathname.startsWith(`${href}/`);
          const cls = 'flex h-8 items-center gap-2.5 rounded-lg px-3 text-sm';
          return (
            <li key={key}>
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
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function Sidebar({ onNavigate }: { onNavigate?: () => void }) {
  const t = useTranslations('nav');
  const { user } = useSession();
  return (
    <nav aria-label={t('label')} className="flex flex-col gap-6 p-3">
      <QuickSearch onOpen={onNavigate} />
      {GROUPS.map((g) => (
        <NavGroup key={g.label} label={t(g.label)} items={g.items} />
      ))}
      {user?.role === 'admin' && <NavGroup label={t('admin')} items={ADMIN} />}
    </nav>
  );
}
