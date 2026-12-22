'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useRef } from 'react';
import { Link } from '@/i18n/navigation';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, ConfirmDelete, Panel, Skeleton } from '@/shared/components/ui';
import { formatDateTime, formatNumber } from '@/shared/utils/format';
import { useAlertActions, useAlerts, useMarkRead, useNotifications } from '../hooks/use-alerts';
import { errorKey } from '../lib/errors';
import type { Alert } from '../types';
import { AlertForm } from './alert-form';
import { NotificationText } from './notification-text';

function Rules({ alerts }: { alerts: Alert[] }) {
  const t = useTranslations('alerts');
  const locale = useLocale();
  const { setActive, remove } = useAlertActions();
  const error = setActive.error ?? remove.error;
  const busy = setActive.isPending || remove.isPending;
  const refocus = useRef<string | null>(null); // the alert whose first button gets the focus
  // After a delete the row is gone: focus the neighbour, else the form.
  const del = (id: string, next?: string) =>
    remove.mutateAsync(id, {
      onSuccess: () => {
        if (next) refocus.current = next;
        else document.getElementById('a-symbol')?.focus();
      },
    });

  if (alerts.length === 0) return <p className="mt-3 text-sm text-text-muted">{t('list.empty')}</p>;
  return (
    <>
      {error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {t(`errors.${errorKey(error)}`)}
        </p>
      )}
      <ul className="mt-3 divide-y divide-hairline">
        {alerts.map((a, i) => (
          <li key={a.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
            <div className="min-w-0 flex-1">
              <p className="num text-sm">
                <Link href={`/stocks/${a.symbol}`} className="font-semibold hover:underline">
                  {a.symbol}
                </Link>{' '}
                {t(`rule.${a.kind}`, { value: formatNumber(locale, a.threshold, a.kind === 'volume_spike' ? 1 : 2) })}
              </p>
              <p className="num mt-0.5 text-xs text-text-muted">
                <span aria-hidden className={a.active ? 'mr-1.5 text-tone-good' : 'mr-1.5'}>
                  {a.active ? '●' : '○'}
                </span>
                {a.active ? t('list.on') : t('list.off')}
                {a.lastTriggeredAt && ` · ${t('list.last', { when: formatDateTime(locale, a.lastTriggeredAt) })}`}
                {a.email && ` · ${t('list.email')}`}
              </p>
            </div>
            <div className="flex gap-1">
              <Button
                ref={(el) => {
                  if (!el || el.disabled || refocus.current !== a.id) return;
                  refocus.current = null;
                  el.focus();
                }}
                size="sm"
                variant="secondary"
                disabled={busy}
                aria-label={t(a.active ? 'list.pauseOf' : 'list.resumeOf', { symbol: a.symbol })}
                onClick={() => setActive.mutate({ id: a.id, active: !a.active })}
              >
                {t(a.active ? 'list.pause' : 'list.resume')}
              </Button>
              <ConfirmDelete
                disabled={busy}
                aria-label={t('list.removeOf', { symbol: a.symbol })}
                onConfirm={() => del(a.id, (alerts[i + 1] ?? alerts[i - 1])?.id)}
              >
                {t('list.remove')}
              </ConfirmDelete>
            </div>
          </li>
        ))}
      </ul>
    </>
  );
}

function Inbox() {
  const t = useTranslations('alerts');
  const locale = useLocale();
  const inbox = useNotifications();
  const { mutate: markRead } = useMarkRead();
  const list = inbox.data?.notifications;
  const loadError = useLoadError(inbox);
  const newest = inbox.data?.unread ? list?.[0]?.createdAt : undefined;

  // Seeing the list is reading it.
  useEffect(() => {
    if (newest) markRead(newest);
  }, [newest, markRead]);

  return (
    <Panel title={t('inbox.title')}>
      {loadError ? (
        <LoadError className="mt-3" onRetry={() => void inbox.refetch()} retrying={inbox.isFetching} />
      ) : !list ? (
        <Skeleton className="mt-3 h-32 w-full" />
      ) : list.length === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('inbox.empty')}</p>
      ) : (
        <ul className="mt-3 divide-y divide-hairline">
          {list.map((n) => (
            <li key={n.id} className="flex items-start gap-3 py-3">
              <span
                aria-hidden
                className={`mt-1.5 size-2 shrink-0 rounded-full ${n.read ? 'bg-transparent' : 'bg-tone-good'}`}
              />
              <div className="min-w-0">
                <p className="text-sm">
                  {!n.read && <span className="sr-only">{t('inbox.new')}: </span>}
                  <NotificationText n={n} />
                </p>
                <p className="num mt-0.5 text-xs text-text-muted">{formatDateTime(locale, n.createdAt)}</p>
              </div>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

export function AlertsView({ initialSymbol }: { initialSymbol?: string }) {
  const t = useTranslations('alerts');
  const alerts = useAlerts();
  const d = alerts.data;
  const loadError = useLoadError(alerts);

  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>
      {d && alerts.isError && (
        <p role="alert" className="text-sm text-danger">
          {t('errors.generic')}
        </p>
      )}
      <div className="grid items-start gap-4 lg:grid-cols-12">
        <div className="space-y-4 lg:col-span-4">
          <AlertForm key={initialSymbol} initialSymbol={initialSymbol} emailEnabled={d?.emailEnabled} />
          <p className="surface p-5 text-xs text-text-muted">{t('rules')}</p>
        </div>
        <div className="space-y-4 lg:col-span-8">
          <Panel title={d ? t('list.title', { count: d.alerts.length, max: d.max }) : t('title')}>
            {d ? (
              <Rules alerts={d.alerts} />
            ) : loadError ? (
              <LoadError className="mt-3" onRetry={() => void alerts.refetch()} retrying={alerts.isFetching} />
            ) : (
              <Skeleton className="mt-3 h-32 w-full" />
            )}
          </Panel>
          <Inbox />
        </div>
      </div>
    </div>
  );
}
