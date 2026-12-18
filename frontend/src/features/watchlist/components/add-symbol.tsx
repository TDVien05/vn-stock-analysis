'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { useCatalog } from '@/features/stocks';
import { Input } from '@/shared/components/ui';

/** Search the listing and add a symbol with one click. */
export function AddSymbol({
  onAdd,
  disabled,
  have,
}: {
  onAdd: (symbol: string) => void;
  disabled: boolean;
  have: Set<string>;
}) {
  const t = useTranslations('watchlist');
  const [text, setText] = useState('');
  const [q, setQ] = useState('');
  useEffect(() => {
    const id = setTimeout(() => setQ(text.trim()), 250);
    return () => clearTimeout(id);
  }, [text]);
  const { data } = useCatalog({ q, marketId: '', groupId: '', index: '', page: 1 });
  const hits = q ? (data?.items ?? []).slice(0, 6) : [];

  return (
    <div>
      <Input
        type="search"
        value={text}
        onChange={(e) => setText(e.target.value)}
        placeholder={t('addPlaceholder')}
        aria-label={t('addPlaceholder')}
        maxLength={60}
        autoComplete="off"
      />
      {hits.length > 0 && (
        <ul className="mt-2 divide-y divide-hairline rounded-lg border border-hairline">
          {hits.map((it) => (
            <li key={it.symbol} className="flex items-center justify-between gap-3 px-3 py-2 text-sm">
              <span className="min-w-0 truncate">
                <span className="font-semibold">{it.symbol}</span>
                <span className="ml-2 text-text-muted">{it.shortName || it.name}</span>
              </span>
              <button
                type="button"
                disabled={disabled || have.has(it.symbol)}
                onClick={() => {
                  onAdd(it.symbol);
                  setText('');
                }}
                className="shrink-0 rounded-md bg-fill px-2.5 py-1 text-xs font-medium hover:bg-surface-2 focus-visible:outline-2 focus-visible:outline-focus disabled:opacity-50"
              >
                {have.has(it.symbol) ? t('added') : t('add')}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
