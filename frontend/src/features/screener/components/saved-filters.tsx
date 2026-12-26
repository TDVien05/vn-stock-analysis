'use client';

import { X } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useRef, useState, type FormEvent } from 'react';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, ConfirmDelete, Input, Label, Panel, Skeleton } from '@/shared/components/ui';
import { useFilterActions, useFilters } from '../hooks/use-filters';
import { errorKey } from '../lib/errors';
import type { Criteria, SavedFilter } from '../types';

/** Saved filters of the signed-in user: apply, delete, and save the criteria in use. */
export function SavedFilters({ current, onApply }: { current: Criteria; onApply: (f: SavedFilter) => void }) {
  const t = useTranslations('screener');
  const { isAuthenticated, status } = useSession();
  const filters = useFilters();
  const { save, remove } = useFilterActions();
  const [name, setName] = useState('');
  const refocus = useRef<string | null>(null); // the filter whose apply button gets the focus
  const empty = Object.keys(current).length === 0;
  const loadError = useLoadError(filters);
  const error = (filters.data && filters.error) ?? save.error ?? remove.error;

  if (status === 'unknown') return null;
  if (!isAuthenticated) {
    return (
      <Panel title={t('saved.title')}>
        <p className="mt-3 text-sm text-text-muted">
          <Link href="/login?next=/screener" className="font-medium text-text underline underline-offset-4">
            {t('saved.signIn')}
          </Link>{' '}
          {t('saved.signInWhy')}
        </p>
      </Panel>
    );
  }

  const submit = (e: FormEvent) => {
    e.preventDefault();
    remove.reset();
    save.mutate({ name: name.trim(), criteria: current }, { onSuccess: () => setName('') });
  };
  const list = filters.data?.filters ?? [];
  // After a delete the row is gone: focus the neighbour's apply button, else the name input.
  const del = (id: string, next: string | null) =>
    remove.mutateAsync(id, {
      onSuccess: () => {
        if (next) refocus.current = next;
        else document.getElementById('s-name')?.focus();
      },
    });

  return (
    <Panel title={t('saved.title')}>
      {loadError ? (
        <LoadError
          className="mt-3"
          onRetry={() => void filters.refetch()}
          retrying={filters.isFetching}
        />
      ) : !filters.data ? (
        <Skeleton className="mt-3 h-9 w-full" />
      ) : list.length === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('saved.empty')}</p>
      ) : (
        <ul className="mt-3 space-y-1">
          {list.map((f, i) => (
            <li key={f.id} className="flex items-center gap-1">
              <button
                type="button"
                ref={(el) => {
                  if (!el || refocus.current !== f.id) return;
                  refocus.current = null;
                  el.focus();
                }}
                onClick={() => onApply(f)}
                className="h-9 min-w-0 flex-1 truncate rounded-lg px-2.5 text-left text-sm hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
              >
                {f.name}
              </button>
              <ConfirmDelete
                aria-label={t('saved.remove', { name: f.name })}
                disabled={remove.isPending}
                onConfirm={() => del(f.id, (list[i + 1] ?? list[i - 1])?.id ?? null)}
                className="grid size-9 place-items-center rounded-lg text-text-muted hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
              >
                <X aria-hidden className="size-4" />
              </ConfirmDelete>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={submit} className="mt-4 border-t border-hairline pt-4">
        <Label htmlFor="s-name">{t('saved.name')}</Label>
        <div className="mt-1.5 flex gap-2">
          <Input
            id="s-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={60}
            autoComplete="off"
          />
          <Button type="submit" variant="secondary" disabled={empty || !name.trim() || save.isPending}>
            {t('saved.save')}
          </Button>
        </div>
        {empty && <p className="mt-1.5 text-xs text-text-muted">{t('saved.needCriteria')}</p>}
        {error && (
          <p role="alert" className="mt-2 text-sm text-danger">
            {t(`errors.${errorKey(error)}`)}
          </p>
        )}
      </form>
    </Panel>
  );
}
