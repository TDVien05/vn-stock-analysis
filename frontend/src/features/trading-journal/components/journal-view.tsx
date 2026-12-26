'use client';

import { useMutation } from '@tanstack/react-query';
import { Download, Plus, Upload } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { useRef, useState } from 'react';
import { useSession } from '@/features/auth';
import { useStreamingSymbols } from '@/features/stocks';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, Input, Label, Panel, Select, Skeleton } from '@/shared/components/ui';
import { exportCsv } from '../api/journal-api';
import { useJournal, useJournalActions } from '../hooks/use-journal';
import { errorKey } from '../lib/errors';
import type { Filters, Trade } from '../types';
import { CsvImport } from './csv-import';
import { Holdings, Statistics } from './overview';
import { ReviewPanel } from './review-panel';
import { TradeForm } from './trade-form';
import { TradeTable, editButtonId } from './trade-table';

const NO_FILTER: Filters = { symbol: '', tag: '', from: '', to: '' };

export function JournalView() {
  const t = useTranslations('journal');
  const { user } = useSession();
  const [filters, setFilters] = useState<Filters>(NO_FILTER);
  // undefined: form closed; null: adding
  const [editing, setEditing] = useState<Trade | null | undefined>(undefined);
  const [importing, setImporting] = useState(false);
  const locale = useLocale();
  const journal = useJournal(filters);
  const actions = useJournalActions();
  const tracked = useStreamingSymbols();
  const j = journal.data;
  const set = (k: keyof Filters) => (e: { target: { value: string } }) =>
    setFilters((f) => ({ ...f, [k]: e.target.value }));
  const filtered = Object.values(filters).some(Boolean);
  const download = useMutation({
    mutationFn: () => exportCsv(locale),
    onSuccess: (blob) => {
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = t('csv.fileName');
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 10_000);
    },
  });
  const loadError = useLoadError(journal);
  const error = (j && journal.error) ?? actions.remove.error ?? download.error;

  const open = (trade: Trade | null) => {
    actions.save.reset();
    setEditing(trade);
    window.scrollTo?.({ top: 0 });
  };
  // Closing the form gives the focus back to the edit button it came from, or to "add" when there is none to
  // focus (adding, or a narrow table, where the edit button sits in the closed details).
  const focusAdd = useRef(false);
  const close = () => {
    const edit = editing && document.getElementById(editButtonId(editing.id));
    edit?.focus();
    focusAdd.current = !edit || document.activeElement !== edit;
    setEditing(undefined);
  };

  const choice = (k: 'symbol' | 'tag', values: string[]) => (
    <div>
      <Label htmlFor={`f-${k}`}>{t(`filter.${k}`)}</Label>
      <Select id={`f-${k}`} value={filters[k]} onChange={set(k)} wrapperClassName="mt-1.5" className="h-9">
        <option value="">{t('filter.all')}</option>
        {values.map((v) => (
          <option key={v}>{v}</option>
        ))}
      </Select>
    </div>
  );

  return (
    <div className="space-y-4">
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
          <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
        </div>
        {editing === undefined && (
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" disabled={download.isPending} onClick={() => download.mutate()}>
              <Download aria-hidden className="size-4" />
              {t('csv.export')}
            </Button>
            <Button variant="secondary" aria-expanded={importing} onClick={() => setImporting((v) => !v)}>
              <Upload aria-hidden className="size-4" />
              {t('csv.import')}
            </Button>
            <Button
              ref={(el) => {
                if (!el || !focusAdd.current) return;
                focusAdd.current = false;
                el.focus();
              }}
              onClick={() => open(null)}
            >
              <Plus aria-hidden className="size-4" />
              {t('add')}
            </Button>
          </div>
        )}
      </header>

      {importing && editing === undefined && (
        <CsvImport onImported={actions.refresh} onClose={() => setImporting(false)} />
      )}

      {editing !== undefined && (
        <TradeForm
          key={editing?.id ?? 'new'}
          trade={editing ?? undefined}
          symbols={[...new Set([...(j?.symbols ?? []), ...(tracked.data ?? [])])]}
          pending={actions.save.isPending}
          error={actions.save.error}
          onCancel={close}
          onSubmit={(input) =>
            actions.save.mutate({ input, id: editing?.id }, { onSuccess: close })
          }
        />
      )}

      {error && (
        <p role="alert" className="text-sm text-danger">
          {t(`errors.${errorKey(error)}`)}
        </p>
      )}

      {loadError ? (
        <LoadError onRetry={() => void journal.refetch()} retrying={journal.isFetching} />
      ) : !j ? (
        <Skeleton className="h-64 w-full" />
      ) : (
        <>
          <div className="surface grid items-end gap-3 px-4 py-3 sm:grid-cols-2 lg:grid-cols-[repeat(4,minmax(0,1fr))_auto]">
            {choice('symbol', j.symbols)}
            {choice('tag', j.tags)}
            {(['from', 'to'] as const).map((k) => (
              <div key={k}>
                <Label htmlFor={`f-${k}`}>{t(`filter.${k}`)}</Label>
                <Input
                  id={`f-${k}`}
                  type="date"
                  value={filters[k]}
                  onChange={set(k)}
                  className="mt-1.5 h-9"
                />
              </div>
            ))}
            <Button size="sm" variant="ghost" disabled={!filtered} onClick={() => setFilters(NO_FILTER)}>
              {t('filter.clear')}
            </Button>
          </div>

          {/* Two independent columns: a short card must not stretch to the height of the one beside it. */}
          <div className="grid items-start gap-4 xl:grid-cols-12">
            <div className="flex min-w-0 flex-col gap-4 xl:col-span-7">
              <Holdings journal={j} />
              <Panel title={t('table.title', { count: j.trades.length })}>
                {j.trades.length === 0 ? (
                  <p className="mt-3 text-sm text-text-muted">
                    {filtered ? t('table.noMatch') : t('table.empty')}
                  </p>
                ) : (
                  <TradeTable trades={j.trades} onEdit={open} onDelete={(id) => actions.remove.mutateAsync(id)} />
                )}
              </Panel>
            </div>
            <div className="flex min-w-0 flex-col gap-4 xl:col-span-5">
              <Statistics journal={j} />
              <ReviewPanel key={user?.id} />
            </div>
          </div>
        </>
      )}
    </div>
  );
}
