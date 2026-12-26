'use client';

import { useTranslations } from 'next-intl';
import { useMemo, useState, type FormEvent } from 'react';
import { useStocksStream, useStreamingSymbols } from '@/features/stocks';
import { LoadError, StreamStatusText, useLoadError } from '@/shared/components/data';
import { Button, Input, Panel, Segmented, Skeleton } from '@/shared/components/ui';
import { errorKey } from '../lib/errors';
import { useWatchlistActions, useWatchlists } from '../hooks/use-watchlists';
import { AddSymbol } from './add-symbol';
import { WatchlistRow, cellX } from './watchlist-row';

/** The user's watchlists. A symbol in any list gets realtime data (while the shared budget allows). */
export function WatchlistView() {
  const t = useTranslations('watchlist');
  const lists = useWatchlists();
  const streaming = useStreamingSymbols();
  const a = useWatchlistActions();
  const [selected, setSelected] = useState<string | null>(null);
  const [newName, setNewName] = useState('');
  const [renaming, setRenaming] = useState<string | null>(null);

  const data = lists.data;
  const loadError = useLoadError(lists);
  const current = data?.find((l) => l.id === selected) ?? data?.[0];

  const symbols = useMemo(() => current?.symbols.map((s) => s.symbol) ?? [], [current]);
  const live = useStocksStream(symbols);
  const realtimeSet = useMemo(() => (streaming.data ? new Set(streaming.data) : null), [streaming.data]);

  const error = a.create.error ?? a.rename.error ?? a.remove.error ?? a.add.error ?? a.removeSymbol.error;

  const submitNew = (e: FormEvent) => {
    e.preventDefault();
    const name = newName.trim();
    if (!name) return;
    a.create.mutate(name, { onSuccess: (w) => (setSelected(w.id), setNewName('')) });
  };

  return (
    <div className="space-y-4">
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
          <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
        </div>
        {symbols.length > 0 && <StreamStatusText status={live} />}
      </header>

      {error && (
        <p role="alert" className="text-sm text-danger">
          {t(`errors.${errorKey(error)}`)}
        </p>
      )}

      <div className="surface flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3">
        {data && data.length > 0 ? (
          <Segmented
            label={t('listsTitle')}
            value={current?.id ?? ''}
            onChange={setSelected}
            options={data.map((l) => ({ value: l.id, label: l.name }))}
          />
        ) : (
          <span className="text-sm font-semibold">{t('listsTitle')}</span>
        )}
        <form onSubmit={submitNew} className="flex items-center gap-2">
          <Input
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            placeholder={t('newListPlaceholder')}
            aria-label={t('newListPlaceholder')}
            maxLength={50}
            className="h-8 w-44 text-xs"
          />
          <Button
            type="submit"
            size="sm"
            variant="secondary"
            disabled={!data || a.create.isPending || !newName.trim()}
          >
            {t('createList')}
          </Button>
        </form>
      </div>

      {loadError ? (
        <Panel title={t('title')}>
          <LoadError
            className="mt-4"
            onRetry={() => void lists.refetch()}
            retrying={lists.isFetching}
          />
        </Panel>
      ) : !data ? (
        <Skeleton className="h-48 w-full" />
      ) : !current ? (
        <Panel title={t('title')}>
          <p className="mt-4 text-sm text-text-muted">{t('noLists')}</p>
        </Panel>
      ) : (
        <div className="grid items-stretch gap-4 xl:grid-cols-12">
          <Panel
            className="flex h-full flex-col xl:col-span-8"
            title={current.name}
            action={
              <div className="flex items-center gap-2">
                {renaming === current.id ? (
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      const name = new FormData(e.currentTarget).get('name');
                      if (typeof name === 'string' && name.trim()) {
                        a.rename.mutate(
                          { id: current.id, name: name.trim() },
                          { onSuccess: () => setRenaming(null) },
                        );
                      }
                    }}
                    className="flex items-center gap-2"
                  >
                    <Input
                      name="name"
                      defaultValue={current.name}
                      aria-label={t('rename')}
                      maxLength={50}
                      autoFocus
                      className="h-7 w-36 text-xs"
                    />
                    <Button type="submit" size="sm" variant="secondary">
                      {t('save')}
                    </Button>
                  </form>
                ) : (
                  <Button size="sm" variant="ghost" onClick={() => setRenaming(current.id)}>
                    {t('rename')}
                  </Button>
                )}
                <Button
                  size="sm"
                  variant="ghost"
                  disabled={a.remove.isPending}
                  onClick={() => {
                    if (window.confirm(t('confirmDelete', { name: current.name })))
                      a.remove.mutate(current.id);
                  }}
                >
                  {t('deleteList')}
                </Button>
              </div>
            }
          >
            {symbols.length === 0 ? (
              <p className="mt-4 grid flex-1 place-items-center rounded-lg bg-surface-2 p-6 text-center text-sm text-text-muted">
                {t('listEmpty')}
              </p>
            ) : (
              <div className="@container mt-3">
                <table className="w-full text-sm">
                  <thead className="bg-surface-2 text-xs text-text-muted">
                    <tr>
                      <th scope="col" className={`${cellX} py-2 text-left font-medium`}>
                        {t('colSymbol')}
                      </th>
                      <th scope="col" className={`${cellX} py-2 text-right font-medium`}>
                        {t('colPrice')}
                      </th>
                      <th scope="col" className={`${cellX} py-2 text-right font-medium`}>
                        {t('colChange')}
                      </th>
                      <th scope="col" className={`${cellX} hidden py-2 text-right font-medium @min-[26rem]:table-cell`}>
                        {t('colVolume')}
                      </th>
                      <th scope="col" className={`${cellX} py-2 text-right font-medium`}>
                        {t('colFeed')}
                      </th>
                      <th scope="col" className="w-10">
                        <span className="sr-only">{t('colActions')}</span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {symbols.map((sym) => (
                      <WatchlistRow
                        key={sym}
                        symbol={sym}
                        realtime={realtimeSet ? realtimeSet.has(sym) : undefined}
                        removing={a.removeSymbol.isPending}
                        onRemove={() => a.removeSymbol.mutate({ id: current.id, symbol: sym })}
                      />
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Panel>

          <div className="flex min-w-0 flex-col gap-4 xl:col-span-4">
            <Panel title={t('addTitle')}>
              <div className="mt-4">
                <AddSymbol
                  disabled={a.add.isPending}
                  have={new Set(symbols)}
                  onAdd={(symbol) => a.add.mutate({ id: current.id, symbol })}
                />
              </div>
            </Panel>
            <Panel title={t('summary.title')} className="flex-1">
              <dl className="num mt-3 space-y-2 text-sm">
                {(
                  [
                    ['symbols', symbols.length],
                    ['realtime', realtimeSet ? symbols.filter((x) => realtimeSet.has(x)).length : null],
                    ['lists', data?.length ?? 0],
                  ] as const
                ).map(([k, v]) => (
                  <div
                    key={k}
                    className="flex justify-between gap-4 border-b border-hairline pb-2 last:border-0 last:pb-0"
                  >
                    <dt className="text-text-muted">{t(`summary.${k}`)}</dt>
                    <dd className="font-semibold">{v ?? '—'}</dd>
                  </div>
                ))}
              </dl>
              <p className="mt-4 text-xs text-text-muted">{t('realtimeNote')}</p>
            </Panel>
          </div>
        </div>
      )}
    </div>
  );
}
