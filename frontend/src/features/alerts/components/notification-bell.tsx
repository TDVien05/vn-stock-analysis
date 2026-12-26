'use client';

import { Bell } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { useNotifications } from '../hooks/use-alerts';

/** Link to the notifications with the number of unread ones. Hidden for guests. */
export function NotificationBell() {
  const t = useTranslations('alerts');
  const { isAuthenticated } = useSession();
  const unread = useNotifications().data?.unread ?? 0;
  if (!isAuthenticated) return null;
  const label = t('bell', { count: unread });
  return (
    <Link
      href="/alerts"
      aria-label={label}
      title={label}
      className="relative grid size-8 shrink-0 place-items-center rounded-lg text-text-muted transition-colors duration-150 hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
    >
      <Bell aria-hidden className="size-4" />
      {unread > 0 && (
        <span
          aria-hidden
          className="num absolute -right-0.5 -top-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-tone-good px-1 text-[10px] font-semibold text-primary-text"
        >
          {unread > 9 ? '9+' : unread}
        </span>
      )}
    </Link>
  );
}
