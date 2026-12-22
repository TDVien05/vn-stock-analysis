'use client';

import { ChevronDown, Pencil, Trash2 } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { Fragment, useState } from 'react';
import { Link } from '@/i18n/navigation';
import { ConfirmDelete, SIDE_TEXT } from '@/shared/components/ui';
import { formatDate, formatNumber } from '@/shared/utils/format';
import { cn } from '@/shared/utils/cn';
import type { Trade } from '../types';
import { Pnl, STICKY_CELL, STICKY_HEAD, ScrollTable } from '@/shared/components/data';
import { TradeDetail } from './trade-detail';

const icon =
  'grid size-7 place-items-center rounded-md text-text-muted hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus';
const head = 'px-2 py-2 font-medium';
// The mirror of STICKY_CELL for the last column. Only when the frame shows every column
// (35rem); a narrower one would hide the profit under it, so there the details hold the buttons.
const actionsCell =
  'sticky right-0 z-1 hidden bg-clip-padding px-2 py-2 before:absolute before:inset-y-0 before:left-0 before:w-px before:bg-hairline @min-[35rem]:table-cell';

/** Id of the edit button in a trade's row, for giving the focus back when the form closes. */
export const editButtonId = (tradeId: string) => `j-edit-${tradeId}`;

function RowActions({
  editId,
  onEdit,
  onDelete,
}: {
  editId?: string;
  onEdit: () => void;
  onDelete: () => unknown;
}) {
  const t = useTranslations('journal.table');
  return (
    <div className="flex items-center gap-1 @min-[35rem]:justify-end">
      <button
        id={editId}
        type="button"
        className={icon}
        aria-label={t('edit')}
        title={t('edit')}
        onClick={onEdit}
      >
        <Pencil aria-hidden className="size-4" />
      </button>
      <ConfirmDelete className={icon} aria-label={t('delete')} title={t('delete')} onConfirm={onDelete}>
        <Trash2 aria-hidden className="size-4" />
      </ConfirmDelete>
    </div>
  );
}

export function TradeTable({
  trades,
  onEdit,
  onDelete,
}: {
  trades: Trade[];
  onEdit: (t: Trade) => void;
  /** The returned promise settles when the delete is done. */
  onDelete: (id: string) => unknown;
}) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const [open, setOpen] = useState<string | null>(null);

  return (
    <ScrollTable label={t('table.title', { count: trades.length })} className="@container mt-3">
      <table className="w-full text-sm">
        <thead className="bg-surface-2 text-left text-xs text-text-muted">
          <tr className="border-b border-hairline">
            <th className={`${head} ${STICKY_HEAD}`}>{t('form.symbol')}</th>
            <th className={head}>{t('form.date')}</th>
            <th className={head}>{t('side.label')}</th>
            <th className={`${head} text-right`}>{t('form.price')}</th>
            <th className={`${head} text-right`}>{t('form.quantity')}</th>
            <th className={`${head} text-right`}>{t('table.pnl')}</th>
            <th className={`${actionsCell} bg-surface-2`}>
              <span className="sr-only">{t('table.actions')}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {trades.map((tr, i) => {
            const del = async () => {
              await onDelete(tr.id);
              // The row is gone: focus the neighbour's edit button (hidden in a narrow frame, where this does nothing).
              const next = trades[i + 1] ?? trades[i - 1];
              if (next) document.getElementById(editButtonId(next.id))?.focus();
            };
            return (
              <Fragment key={tr.id}>
                <tr className="border-b border-hairline">
                  <td className={`px-2 py-2 ${STICKY_CELL}`}>
                    <div className="flex items-start gap-1">
                      <button
                        type="button"
                        className={cn(icon, '-my-1 shrink-0')}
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
                      <div>
                        <Link href={`/stocks/${tr.symbol}`} className="font-semibold hover:underline">
                          {tr.symbol}
                        </Link>
                        {tr.tags.length > 0 && (
                          <span className="block max-w-20 text-xs text-text-muted wrap-break-word">
                            {tr.tags.join(', ')}
                          </span>
                        )}
                      </div>
                    </div>
                  </td>
                  <td className="num whitespace-nowrap px-2 py-2">
                    {formatDate(locale, `${tr.date}T05:00:00Z`, { dateStyle: 'short' })}
                  </td>
                  <td className={cn('px-2 py-2 font-medium', SIDE_TEXT[tr.side])}>{t(`side.${tr.side}`)}</td>
                  <td className="num px-2 py-2 text-right">{formatNumber(locale, tr.price)}</td>
                  <td className="num px-2 py-2 text-right">{formatNumber(locale, tr.quantity)}</td>
                  <td className="px-2 py-2 text-right">
                    {tr.side === 'sell' ? <Pnl value={tr.pnl} percent={tr.pnlPct} locale={locale} /> : null}
                  </td>
                  <td className={`${actionsCell} bg-surface`}>
                    <RowActions editId={editButtonId(tr.id)} onEdit={() => onEdit(tr)} onDelete={del} />
                  </td>
                </tr>
                {open === tr.id && (
                  <tr className="border-b border-hairline">
                    <td colSpan={7} className="px-2">
                      {/* As wide as the visible frame and stuck to it: the text does not scroll with the columns. */}
                      <div className="sticky left-2 w-[calc(100cqw-1rem)]">
                        <div className="pt-3 @min-[35rem]:hidden">
                          <RowActions onEdit={() => onEdit(tr)} onDelete={del} />
                        </div>
                        <TradeDetail trade={tr} />
                      </div>
                    </td>
                  </tr>
                )}
              </Fragment>
            );
          })}
        </tbody>
      </table>
    </ScrollTable>
  );
}
