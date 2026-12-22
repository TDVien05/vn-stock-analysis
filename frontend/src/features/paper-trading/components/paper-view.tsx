'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useRef, useState, type ReactNode } from 'react';
import { Link } from '@/i18n/navigation';
import { LoadError, Pnl, STICKY_CELL, STICKY_HEAD, ScrollTable, useLoadError } from '@/shared/components/data';
import { Button, Panel, Skeleton, Term, type GlossaryId, SIDE_TEXT } from '@/shared/components/ui';
import { formatDate, formatDateTime, formatNumber, formatVnd } from '@/shared/utils/format';
import { useAccount, usePaperActions } from '../hooks/use-paper';
import { errorKey } from '../lib/errors';
import type { Account } from '../types';
import { OrderForm } from './order-form';

const head = 'px-2 py-2 font-medium';
const cell = 'num px-2 py-2 text-right';
const HOLDING_TERMS: Partial<Record<string, GlossaryId>> = {
  sellable: 'sellable',
  avgCost: 'avgCost',
  unrealized: 'unrealized',
};

/** The first column (the symbol) stays in view; the first `textColumns` are text, the rest numbers. */
function Table({
  label,
  headers,
  textColumns,
  children,
}: {
  label: string;
  headers: ReactNode[];
  textColumns: number;
  children: ReactNode;
}) {
  return (
    <ScrollTable label={label} className="mt-3">
      <table className="w-full min-w-[640px] text-sm">
        <thead className="bg-surface-2 text-xs text-text-muted">
          <tr className="border-b border-hairline">
            {headers.map((h, i) => (
              <th
                key={i}
                className={`${head} ${i === 0 ? STICKY_HEAD : ''} ${i < textColumns ? 'text-left' : 'text-right'}`}
              >
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </ScrollTable>
  );
}

function Symbol({ value }: { value: string }) {
  return (
    <Link href={`/stocks/${value}`} className="font-semibold hover:underline">
      {value}
    </Link>
  );
}

function Summary({ account }: { account: Account }) {
  const t = useTranslations('paper.summary');
  const locale = useLocale();
  const money = (v: number | null) => (v === null ? '—' : formatVnd(locale, v));
  const items: [string, ReactNode][] = [
    ['total', money(account.total)],
    ['cash', money(account.cash)],
    ['pnl', <Pnl key="p" value={account.pnl} percent={account.pnlPct} locale={locale} />],
    ['realized', <Pnl key="r" value={account.realized} locale={locale} />],
  ];
  return (
    <Panel title={t('title', { amount: money(account.initialCash) })}>
      <dl className="num mt-3 grid grid-cols-2 gap-4 xl:grid-cols-4">
        {items.map(([k, v]) => (
          <div key={k}>
            <dt className="text-xs text-text-muted">
              {k === 'realized' ? <Term id="realized">{t(k)}</Term> : t(k)}
            </dt>
            <dd className="mt-1 text-lg font-semibold sm:text-xl tracking-tight">{v}</dd>
          </div>
        ))}
      </dl>
    </Panel>
  );
}

export function PaperView() {
  const t = useTranslations('paper');
  const locale = useLocale();
  const account = useAccount();
  const { reset } = usePaperActions();
  const [confirm, setConfirm] = useState(false);
  const refocus = useRef(false); // after the question closes, focus returns to the button that opened it
  const close = () => {
    refocus.current = true;
    setConfirm(false);
  };
  const a = account.data;
  const loadError = useLoadError(account);
  const error = (a && account.error) ?? reset.error;
  const n = (v: number | null) => (v === null ? '—' : formatNumber(locale, v));

  return (
    <div className="space-y-4">
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
          <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
        </div>
        {a && (
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <p role="status" className="text-xs text-text-muted">
              <span className={a.market.open ? 'mr-1.5 text-tone-good' : 'mr-1.5'} aria-hidden>
                {a.market.open ? '●' : '○'}
              </span>
              <span className={a.market.open ? 'font-medium text-text' : ''}>
                {a.market.open
                  ? t('market.open')
                  : t('market.closed', {
                      date: a.market.nextWorkingDate
                        ? formatDate(locale, `${a.market.nextWorkingDate}T05:00:00Z`)
                        : '—',
                    })}
              </span>
            </p>
            {confirm ? (
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm">{t('reset.ask')}</span>
                <Button
                  autoFocus
                  size="sm"
                  variant="secondary"
                  className="text-danger"
                  onClick={() => (reset.mutate(), close())}
                >
                  {t('reset.confirm')}
                </Button>
                <Button size="sm" variant="ghost" onClick={close}>
                  {t('reset.cancel')}
                </Button>
              </div>
            ) : (
              <Button
                ref={(el) => {
                  if (!el || el.disabled || !refocus.current) return; // wait until the reset is done
                  refocus.current = false;
                  el.focus();
                }}
                size="sm"
                variant="secondary"
                disabled={reset.isPending}
                onClick={() => setConfirm(true)}
              >
                {t('reset.button')}
              </Button>
            )}
          </div>
        )}
      </header>

      {error && (
        <p role="alert" className="text-sm text-danger">
          {t(`errors.${errorKey(error)}`)}
        </p>
      )}

      {loadError ? (
        <LoadError onRetry={() => void account.refetch()} retrying={account.isFetching} />
      ) : !a ? (
        <Skeleton className="h-64 w-full" />
      ) : (
        <>
          <Summary account={a} />

          <div className="grid items-stretch gap-4 xl:grid-cols-12">
            <div className="flex min-w-0 flex-col gap-4 xl:col-span-4">
              <OrderForm account={a} />
              <p className="surface flex-1 p-5 text-xs text-text-muted">{t('rules')}</p>
            </div>

            <div className="flex min-w-0 flex-col gap-4 xl:col-span-8">
              <Panel title={t('holdings.title')}>
                {a.holdings.length === 0 ? (
                  <p className="mt-3 text-sm text-text-muted">{t('holdings.empty')}</p>
                ) : (
                  <Table
                    label={t('holdings.title')}
                    textColumns={1}
                    headers={['symbol', 'quantity', 'sellable', 'avgCost', 'last', 'value', 'unrealized'].map(
                      (k) => {
                        const term = HOLDING_TERMS[k];
                        const label = t(`holdings.${k}`);
                        return term ? <Term id={term}>{label}</Term> : label;
                      },
                    )}
                  >
                    {a.holdings.map((h) => (
                      <tr key={h.symbol} className="group border-b border-hairline last:border-0 hover:bg-fill/60">
                        <td className={`px-2 py-2 ${STICKY_CELL}`}>
                          <Symbol value={h.symbol} />
                        </td>
                        <td className={cell}>{n(h.quantity)}</td>
                        <td className={cell}>
                          {n(h.sellable)}
                          {h.nextArrival && (
                            <span className="block text-xs text-text-muted">
                              {t('holdings.arrives', { when: formatDateTime(locale, h.nextArrival) })}
                            </span>
                          )}
                        </td>
                        <td className={cell}>{n(h.avgCost)}</td>
                        <td className={cell}>{n(h.last)}</td>
                        <td className={cell}>{n(h.value)}</td>
                        <td className="px-2 py-2 text-right">
                          <Pnl value={h.unrealized} percent={h.unrealizedPct} locale={locale} />
                        </td>
                      </tr>
                    ))}
                  </Table>
                )}
              </Panel>

              <Panel title={t('history.title', { count: a.fills.length })}>
                {a.fills.length === 0 ? (
                  <p className="mt-3 text-sm text-text-muted">{t('history.empty')}</p>
                ) : (
                  <Table
                    label={t('history.title', { count: a.fills.length })}
                    textColumns={3}
                    headers={['symbol', 'time', 'side', 'quantity', 'price', 'fees', 'pnl'].map((k) =>
                      t(`history.${k}`),
                    )}
                  >
                    {a.fills.map((f) => (
                      <tr key={f.id} className="group border-b border-hairline last:border-0 hover:bg-fill/60">
                        <td className={`px-2 py-2 ${STICKY_CELL}`}>
                          <Symbol value={f.symbol} />
                        </td>
                        <td className="num whitespace-nowrap px-2 py-2">
                          {formatDateTime(locale, f.filledAt)}
                        </td>
                        <td className={`px-2 py-2 font-medium ${SIDE_TEXT[f.side]}`}>{t(`side.${f.side}`)}</td>
                        <td className={cell}>{n(f.quantity)}</td>
                        <td className={cell}>{n(f.price)}</td>
                        <td className={cell}>{n(f.fee + f.tax)}</td>
                        <td className="px-2 py-2 text-right">
                          {f.side === 'sell' && <Pnl value={f.pnl} locale={locale} />}
                        </td>
                      </tr>
                    ))}
                  </Table>
                )}
              </Panel>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
