'use client';

import { PanelLeftClose, PanelLeftOpen } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useState, type ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';
import { SIDEBAR_COOKIE } from '../sidebar-cookie';
import { Sidebar } from './sidebar';

type Props = {
  initialCollapsed: boolean;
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
      <aside className="hidden min-w-0 border-r border-hairline bg-surface md:sticky md:top-0 md:flex md:h-dvh md:flex-col">
        <div className={cn('flex h-14 items-center gap-1', collapsed ? 'justify-center px-2' : 'justify-between pl-6 pr-2')}>
          {!collapsed && <div className="min-w-0">{brand}</div>}
          <button
            type="button"
            onClick={() => toggle(!collapsed)}
            aria-label={label}
            title={label}
            aria-expanded={!collapsed}
            className="grid size-8 shrink-0 place-items-center rounded-lg text-text-muted transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
          >
            {collapsed ? <PanelLeftOpen aria-hidden className="size-4" /> : <PanelLeftClose aria-hidden className="size-4" />}
          </button>
        </div>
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
