'use client';

import {
  BellRing,
  BookA,
  BookOpen,
  Gamepad2,
  CandlestickChart,
  Eye,
  FileUp,
  Filter,
  LayoutDashboard,
  LineChart,
  Newspaper,
  Search,
  type LucideIcon,
} from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { Link, usePathname } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';
import { QuickSearch } from './quick-search';

type Item = { key: string; href: string; icon: LucideIcon };

// Grouped by what the user is doing: reading the market, following symbols, their own trades.
export const NAV_GROUPS: { label: string; items: Item[] }[] = [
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
  {
    label: 'groupHelp',
    items: [{ key: 'glossary', href: '/glossary', icon: BookA }],
  },
];

// Shown to admins only; the API enforces the role.
const ADMIN: Item[] = [{ key: 'adminCompany', href: '/admin/company', icon: FileUp }];

function NavGroup({ label, items, collapsed }: { label: string; items: Item[]; collapsed: boolean }) {
  const t = useTranslations('nav');
  const pathname = usePathname();
  return (
    <div>
      <p
        className={cn(
          'px-3 pb-1.5 font-mono text-[11px] font-medium tracking-[0.05em] text-text-muted uppercase',
          collapsed && 'sr-only',
        )}
      >
        {label}
      </p>
      <ul className="space-y-0.5">
        {items.map(({ key, href, icon: Icon }) => {
          const active = pathname === href || pathname.startsWith(`${href}/`);
          return (
            <li key={key}>
              <Link
                href={href}
                aria-current={active ? 'page' : undefined}
                title={collapsed ? t(key) : undefined}
                className={cn(
                  'flex h-8 items-center gap-2.5 rounded-lg text-sm',
                  collapsed ? 'justify-center' : 'px-3',
                  'transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-focus',
                  active
                    ? 'bg-fill font-semibold text-text'
                    : 'text-text-muted hover:bg-fill hover:text-text',
                )}
              >
                <Icon aria-hidden className={cn('size-4 shrink-0', active && 'text-text')} />
                <span className={collapsed ? 'sr-only' : 'truncate'}>{t(key)}</span>
              </Link>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

/**
 * The page links, grouped by purpose. `collapsed` shows icons only (names stay for screen readers and as
 * tooltips); its search icon asks the frame to expand, since the search box needs the width.
 */
export function Sidebar({
  onNavigate,
  collapsed = false,
  onExpand,
  focusSearch = false,
}: {
  onNavigate?: () => void;
  collapsed?: boolean;
  onExpand?: () => void;
  /** Put the focus in the search field when it mounts (set when the expand came from search). */
  focusSearch?: boolean;
}) {
  const t = useTranslations('nav');
  const { user } = useSession();
  return (
    <nav aria-label={t('label')} className={cn('flex flex-col p-3', collapsed ? 'gap-4' : 'gap-6')}>
      {collapsed ? (
        <button
          type="button"
          onClick={onExpand}
          aria-label={t('search')}
          title={t('search')}
          className="grid h-8 place-items-center rounded-lg text-text-muted transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
        >
          <Search aria-hidden className="size-4" />
        </button>
      ) : (
        <QuickSearch onOpen={onNavigate} focusOnMount={focusSearch} />
      )}
      {NAV_GROUPS.map((g) => (
        <NavGroup key={g.label} label={t(g.label)} items={g.items} collapsed={collapsed} />
      ))}
      {user?.role === 'admin' && <NavGroup label={t('admin')} items={ADMIN} collapsed={collapsed} />}
    </nav>
  );
}
