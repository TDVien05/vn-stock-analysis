'use client';

import { ChevronDown, Pencil, Trash2 } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { Fragment, useRef, useState } from 'react';
import { Link } from '@/i18n/navigation';
import { Button } from '@/shared/components/ui';
import { formatDate, formatNumber } from '@/shared/utils/format';
import { cn } from '@/shared/utils/cn';
import type { Trade } from '../types';
import { Pnl, STICKY_CELL, STICKY_HEAD, ScrollTable } from '@/shared/components/data';
import { TradeDetail } from './trade-detail';

const icon =
  'grid size-7 place-items-center rounded-md text-text-muted hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus';
const head = 'px-2 py-2 font-medium';

export function TradeTable({
  trades,
  onEdit,
  onDelete,
}: {
  trades: Trade[];
  onEdit: (t: Trade) => void;
  onDelete: (id: string) => void;
}) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const [open, setOpen] = useState<string | null>(null);
  const [confirm, setConfirm] = useState<string | null>(null);
  const refocus = useRef<string | null>(null); // the trade whose delete button gets the focus back
  const close = (id: string) => {
    refocus.current = id;
    setConfirm(null);
  };

  return (
    <ScrollTable label={t('table.title', { count: trades.length })} className="mt-3">
      <table className="w-full min-w-[640px] text-sm">
        <thead className="bg-surface-2 text-left text-xs text-text-muted">
          <tr className="border-b border-hairline">
            <th className={`${head} ${STICKY_HEAD}`}>{t('form.symbol')}</th>
            <th className={head}>{t('form.date')}</th>
            <th className={head}>{t('side.label')}</th>
            <th className={`${head} text-right`}>{t('form.price')}</th>
            <th className={`${head} text-right`}>{t('form.quantity')}</th>
            <th className={`${head} text-right`}>{t('table.pnl')}</th>
            <th className={head}>
              <span className="sr-only">{t('table.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {trades.map((tr) => (
            <Fragment key={tr.id}>
              <tr className="border-b border-hairline">
                <td className={`px-2 py-2 ${STICKY_CELL}`}>
                  <Link href={`/stocks/${tr.symbol}`} className="font-semibold hover:underline">
                    {tr.symbol}
                  </Link>
                  {tr.tags.length > 0 && (
                    // Under the symbol on a phone, so the column that stays does not take half the screen.
                    <span className="block max-w-28 text-xs text-text-muted sm:ml-2 sm:inline">
                      {tr.tags.join(', ')}
                    </span>
                  )}
                </td>
                <td className="num whitespace-nowrap px-2 py-2">
                  {formatDate(locale, `${tr.date}T05:00:00Z`)}
                </td>
                <td className="px-2 py-2">{t(`side.${tr.side}`)}</td>
                <td className="num px-2 py-2 text-right">{formatNumber(locale, tr.price)}</td>
                <td className="num px-2 py-2 text-right">{formatNumber(locale, tr.quantity)}</td>
                <td className="whitespace-nowrap px-2 py-2 text-right">
                  {tr.side === 'sell' ? <Pnl value={tr.pnl} percent={tr.pnlPct} locale={locale} /> : null}
                </td>
                <td className="px-2 py-2">
                  <div className="flex items-center justify-end gap-1">
                    {confirm === tr.id ? (
                      <>
                        <Button
                          autoFocus
                          size="sm"
                          variant="secondary"
                          className="text-danger"
                          onClick={() => (onDelete(tr.id), close(tr.id))}
                        >
                          {t('table.confirmDelete')}
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => close(tr.id)}>
                          {t('form.cancel')}
                        </Button>
                      </>
                    ) : (
                      <>
                        <button
                          type="button"
                          className={icon}
                          aria-expanded={open === tr.id}
                          aria-label={t('table.details')}
                          title={t('table.details')}
                          onClick={() => setOpen(open === tr.id ? null : tr.id)}
                        >
                          <ChevronDown
                            aria-hidden
                            className={cn(
                              'size-4 transition-transform duration-150 ease-apple',
                              open !== tr.id && '-rotate-90',
                            )}
                          />
                        </button>
                        <button
                          type="button"
                          className={icon}
                          aria-label={t('table.edit')}
                          title={t('table.edit')}
                          onClick={() => onEdit(tr)}
                        >
                          <Pencil aria-hidden className="size-4" />
                        </button>
                        <button
                          type="button"
                          ref={(el) => {
                            if (!el || refocus.current !== tr.id) return;
                            refocus.current = null;
                            el.focus();
                          }}
                          className={icon}
                          aria-label={t('table.delete')}
                          title={t('table.delete')}
                          onClick={() => setConfirm(tr.id)}
                        >
                          <Trash2 aria-hidden className="size-4" />
                        </button>
                      </>
                    )}
                  </div>
                </td>
              </tr>
              {open === tr.id && (
                <tr className="border-b border-hairline">
                  <td colSpan={7} className="px-2">
                    <TradeDetail trade={tr} />
                  </td>
                </tr>
              )}
            </Fragment>
          ))}
        </tbody>
      </table>
    </ScrollTable>
  );
}
