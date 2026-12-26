'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { BoardResults, FacetPicker } from '@/features/stocks';
import { Button, Input, Label, Panel } from '@/shared/components/ui';
import { EMPTY, NUMBERS, compact, parseDraft, toDraft, type Draft, type NumberKey } from '../lib/criteria';
import type { Criteria } from '../types';
import { SavedFilters } from './saved-filters';

/** Stock screener (BUSINESS.md §7): facets apply at once, numbers when the form is sent. */
export function ScreenerView() {
  const t = useTranslations('screener');
  const locale = useLocale();
  const [criteria, setCriteria] = useState<Criteria>({});
  const [draft, setDraft] = useState<Draft>(EMPTY);
  const [invalid, setInvalid] = useState<NumberKey[]>([]);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const r = parseDraft(draft);
    setInvalid(r.invalid);
    if (r.invalid.length > 0) return;
    const { marketId, groupId, index, sector } = criteria;
    setCriteria(compact({ marketId, groupId, index, sector, ...r.numbers }));
  };
  const apply = (c: Criteria) => {
    setCriteria(compact(c));
    setDraft(toDraft(c, locale));
    setInvalid([]);
  };

  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>
      <div className="grid items-start gap-4 xl:grid-cols-12">
        <Panel title={t('criteria')} className="xl:col-span-8">
          <form onSubmit={submit} noValidate className="mt-3 space-y-4">
            <FacetPicker value={criteria} onChange={(v) => setCriteria(compact(v))} />
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
              {NUMBERS.map((k) => (
                // At the bottom of its cell: inputs line up when one label takes two lines.
                <div key={k} className="flex flex-col justify-end">
                  <Label htmlFor={`s-${k}`}>{t(`field.${k}`)}</Label>
                  <Input
                    id={`s-${k}`}
                    inputMode={k === 'minChange' || k === 'maxChange' ? 'text' : 'decimal'}
                    value={draft[k]}
                    onChange={(e) => setDraft((d) => ({ ...d, [k]: e.target.value }))}
                    invalid={invalid.includes(k)}
                    autoComplete="off"
                    className="num mt-1.5 h-9"
                  />
                </div>
              ))}
            </div>
            {invalid.length > 0 && (
              <p role="alert" className="text-sm text-danger">
                {t('invalid')}
              </p>
            )}
            <div className="flex gap-2">
              <Button type="submit">{t('run')}</Button>
              <Button variant="ghost" onClick={() => apply({})}>
                {t('clear')}
              </Button>
            </div>
          </form>
        </Panel>
        <div className="xl:col-span-4">
          <SavedFilters current={criteria} onApply={(f) => apply(f.criteria)} />
        </div>
      </div>
      <Panel title={t('results')}>
        <BoardResults criteria={criteria} />
        <p className="mt-3 text-xs text-text-muted">{t('note')}</p>
      </Panel>
    </div>
  );
}
