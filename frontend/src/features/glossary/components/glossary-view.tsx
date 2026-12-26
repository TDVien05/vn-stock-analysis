'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useId, useMemo, useRef, useState } from 'react';
import { Input, Label, type GlossaryId } from '@/shared/components/ui';
import { GLOSSARY_GROUPS } from '../groups';

function normalize(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/đ/g, 'd');
}

/**
 * Searchable glossary of financial terms and system concepts. All entries stay in the initial
 * server-rendered HTML so /glossary#<id> scrolls natively.
 */
export function GlossaryView() {
  const t = useTranslations('glossary');
  const tPage = useTranslations('glossaryPage');
  const searchId = useId();
  const [query, setQuery] = useState('');
  const pendingHash = useRef<string | null>(null);

  useEffect(() => {
    const onHashChange = () => {
      const id = window.location.hash.slice(1);
      if (!id) return;
      if (!document.getElementById(id)) {
        pendingHash.current = id;
        setQuery('');
      }
    };
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  useEffect(() => {
    if (!pendingHash.current) return;
    const id = pendingHash.current;
    pendingHash.current = null;
    document.getElementById(id)?.scrollIntoView();
    // The entry was not in the page at the hash change: go to the hash again so `:target` marks it.
    window.location.replace(`#${id}`);
  }, [query]);

  const filtered = useMemo(() => {
    const q = normalize(query.trim());
    return GLOSSARY_GROUPS.map((group) => {
      const ids = q
        ? group.ids.filter((id) => {
            const title = t(`${id}.title`);
            const body = t(`${id}.body`);
            return (
              normalize(id).includes(q) ||
              normalize(title).includes(q) ||
              normalize(body).includes(q)
            );
          })
        : [...group.ids];
      return { key: group.key, ids };
    }).filter((group) => group.ids.length > 0);
  }, [query, t]);

  const count = filtered.reduce((sum, group) => sum + group.ids.length, 0);

  return (
    <div className="space-y-6">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{tPage('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{tPage('subtitle')}</p>
        <p className="mt-2 text-xs text-text-muted">{tPage('note')}</p>
      </header>

      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="w-full max-w-sm">
          <Label htmlFor={searchId}>{tPage('search')}</Label>
          <Input
            id={searchId}
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={tPage('searchPlaceholder')}
            autoComplete="off"
            className="mt-1.5"
          />
        </div>
        <p role="status" className="num text-xs text-text-muted">
          {tPage('count', { count })}
        </p>
      </div>

      {filtered.length > 0 && (
        <nav aria-label={tPage('groupsLabel')} className="flex flex-wrap gap-2">
          {filtered.map((group) => (
            <a
              key={group.key}
              href={`#group-${group.key}`}
              className="rounded-lg border border-hairline bg-surface px-3 py-1.5 text-xs font-medium text-text-muted transition-colors hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
            >
              {tPage(`groups.${group.key}`)}
            </a>
          ))}
        </nav>
      )}

      {filtered.length === 0 ? (
        <p className="rounded-xl border border-hairline bg-surface p-6 text-center text-sm text-text-muted">
          {tPage('empty')}
        </p>
      ) : (
        <div className="space-y-8">
          {filtered.map((group) => (
            <section
              key={group.key}
              id={`group-${group.key}`}
              aria-labelledby={`group-heading-${group.key}`}
              className="scroll-mt-16 space-y-3"
            >
              <h2 id={`group-heading-${group.key}`} className="text-base font-semibold tracking-tight">
                {tPage(`groups.${group.key}`)}
              </h2>
              <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                {group.ids.map((id: GlossaryId) => {
                  const formula = t.has(`${id}.formula`) ? t(`${id}.formula` as never) : null;
                  return (
                    <article
                      key={id}
                      id={id}
                      className="scroll-mt-16 rounded-xl border border-hairline bg-surface p-4 transition-colors target:border-primary target:bg-surface-2 target:ring-2 target:ring-primary/20"
                    >
                      <h3 className="text-sm font-semibold text-text">{t(`${id}.title`)}</h3>
                      <p className="mt-1.5 text-sm leading-relaxed text-text-muted">{t(`${id}.body`)}</p>
                      {formula && (
                        <div className="mt-3">
                          <p className="text-xs font-medium text-text-muted">{tPage('formula')}</p>
                          <p className="num mt-1 rounded-lg bg-fill px-2.5 py-1.5 text-xs font-medium text-text">
                            {formula}
                          </p>
                        </div>
                      )}
                    </article>
                  );
                })}
              </div>
            </section>
          ))}
        </div>
      )}
    </div>
  );
}
