'use client';

import { TriangleAlert } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useEffect } from 'react';
import { usePathname } from '@/i18n/navigation';
import { Button } from '@/shared/components/ui';
import { installAuthBridge, refreshSession } from '../session';
import { useAuthStore } from '../store/auth-store';

installAuthBridge();

/** Wait before each retry while the API is unreachable; the last value repeats. */
const RETRY_DELAYS_MS = [5_000, 10_000, 20_000, 30_000];

/**
 * On first load the access token is gone (memory only), so try to restore it from the refresh cookie.
 * If the API cannot be reached, keep retrying (backoff, and at once when the browser comes back online)
 * and show a small notice outside the landing page.
 */
export function AuthBootstrap() {
  const t = useTranslations('auth.offline');
  const offline = useAuthStore((s) => s.offline);
  const onLanding = usePathname() === '/';

  useEffect(() => {
    if (useAuthStore.getState().status === 'unknown') void refreshSession();
  }, []);

  useEffect(() => {
    if (!offline) return;
    let cancelled = false;
    let attempt = 0;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const schedule = () => {
      clearTimeout(timer);
      if (cancelled) return;
      timer = setTimeout(retry, RETRY_DELAYS_MS[Math.min(attempt++, RETRY_DELAYS_MS.length - 1)]);
    };
    const retry = () => {
      clearTimeout(timer);
      void refreshSession().then(schedule);
    };
    schedule();
    window.addEventListener('online', retry);
    return () => {
      cancelled = true;
      clearTimeout(timer);
      window.removeEventListener('online', retry);
    };
  }, [offline]);

  if (!offline || onLanding) return null;
  return (
    <div
      role="status"
      className="fixed bottom-4 left-1/2 z-50 flex w-max max-w-[calc(100vw-2rem)] -translate-x-1/2 items-center gap-3 rounded-xl border border-warning/60 bg-raised py-2 pl-4 pr-2 text-sm text-text shadow-soft"
    >
      <TriangleAlert aria-hidden className="size-4 shrink-0 text-warning" />
      <span>{t('message')}</span>
      <Button variant="secondary" size="sm" className="shrink-0" onClick={() => void refreshSession()}>
        {t('retry')}
      </Button>
    </div>
  );
}
