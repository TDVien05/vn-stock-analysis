'use client';

import { ChevronLeft } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useState, type ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';
import { SIDEBAR_COOKIE } from '../sidebar-cookie';
import { Sidebar } from './sidebar';

type Props = {
  initialCollapsed: boolean;
  /** Its label hides itself with `group-data-[collapsed=true]/sidebar:sr-only`. */
  brand: ReactNode;
  /** Account row for the wide sidebar and its avatar-only form for the narrow one. */
  account: ReactNode;
  accountCompact: ReactNode;
  tools: ReactNode;
  children: ReactNode;
};

/** Desktop app frame: a sidebar that folds down to its icons, and the page column. */
export function SidebarShell({ initialCollapsed, brand, account, accountCompact, tools, children }: Props) {
  const t = useTranslations('nav');
  const [collapsed, setCollapsed] = useState(initialCollapsed);
  const toggle = (next: boolean) => {
    setCollapsed(next);
    document.cookie = `${SIDEBAR_COOKIE}=${next ? 1 : 0}; path=/; max-age=31536000; samesite=lax`;
  };
  const label = collapsed ? t('expand') : t('collapse');

  return (
    <div
      className={cn(
        'min-h-dvh bg-surface-2 dark:bg-bg md:grid md:transition-[grid-template-columns] md:duration-200 md:ease-apple motion-reduce:transition-none',
        collapsed ? 'md:grid-cols-[4rem_1fr]' : 'md:grid-cols-[15rem_1fr]',
      )}
    >
      <aside
        data-collapsed={collapsed}
        className="group/sidebar hidden min-w-0 border-r border-hairline bg-surface md:sticky md:top-0 md:z-10 md:flex md:h-dvh md:flex-col"
      >
        <div className={cn('flex h-14 items-center', collapsed ? 'justify-center' : 'px-6')}>{brand}</div>
        {/* On the border, outside the brand row, so it never covers the app name. */}
        <button
          type="button"
          onClick={() => toggle(!collapsed)}
          aria-label={label}
          title={label}
          aria-expanded={!collapsed}
          className="absolute -right-3 top-4 grid size-6 place-items-center rounded-full border border-hairline bg-surface text-text-muted transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
        >
          <ChevronLeft aria-hidden className={cn('size-3.5', collapsed && 'rotate-180')} />
        </button>
        <div className="flex-1 overflow-y-auto overflow-x-hidden">
          <Sidebar collapsed={collapsed} onExpand={() => toggle(false)} />
        </div>
        <section
          aria-label={t('account')}
          className={cn('flex items-center gap-1 border-t border-hairline p-2', collapsed && 'flex-col')}
        >
          {collapsed ? accountCompact : <div className="min-w-0 flex-1">{account}</div>}
          {tools}
        </section>
      </aside>
      {children}
    </div>
  );
}
