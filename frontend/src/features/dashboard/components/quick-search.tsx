'use client';

import { Search } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';
import { useCatalog } from '@/features/stocks';
import { useRouter } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';

const MAX = 8;

/** Find a symbol by code or company name and open it. Ctrl/⌘ K focuses the field. */
export function QuickSearch({ onOpen, focusOnMount = false }: { onOpen?: () => void; focusOnMount?: boolean }) {
  const t = useTranslations('nav');
  const router = useRouter();
  const listId = useId();
  const input = useRef<HTMLInputElement>(null);
  const [text, setText] = useState('');
  const [q, setQ] = useState('');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);

  useEffect(() => {
    const id = setTimeout(() => setQ(text.trim()), 200);
    return () => clearTimeout(id);
  }, [text]);

  useEffect(() => {
    if (focusOnMount) input.current?.focus();
  }, [focusOnMount]);

  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      // Two fields exist (sidebar and phone drawer); only the visible one answers.
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' && input.current?.offsetParent) {
        e.preventDefault();
        input.current.focus();
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  const search = useCatalog({ q, marketId: '', groupId: '', index: '', page: 1 }, { enabled: q !== '' });
  const ready = q !== '' && q === text.trim();
  const items = ready ? (search.data?.items.slice(0, MAX) ?? []) : [];
  const expanded = open && text.trim() !== '';

  const go = (symbol: string) => {
    setText('');
    setOpen(false);
    input.current?.blur();
    onOpen?.();
    router.push(`/stocks/${symbol}`);
  };
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const step = e.key === 'ArrowDown' ? 1 : -1;
      if (items.length) setActive((i) => (i + step + items.length) % items.length);
    } else if (e.key === 'Enter' && items[active]) {
      e.preventDefault();
      go(items[active].symbol);
    } else if (e.key === 'Escape' && expanded) {
      e.preventDefault(); // close the list, not the drawer around it
      e.stopPropagation();
      setOpen(false);
    }
  };

  return (
    <div className="relative" onBlur={(e) => !e.currentTarget.contains(e.relatedTarget) && setOpen(false)}>
      <Search
        aria-hidden
        className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-text-muted"
      />
      <input
        ref={input}
        type="search"
        role="combobox"
        aria-label={t('search')}
        aria-expanded={expanded}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={expanded && items[active] ? `${listId}-${active}` : undefined}
        placeholder={t('search')}
        value={text}
        maxLength={60}
        autoComplete="off"
        onChange={(e) => {
          setText(e.target.value);
          setActive(0);
          setOpen(true);
        }}
        onFocus={() => setOpen(true)}
        onKeyDown={onKeyDown}
        className="h-9 w-full rounded-lg border border-hairline bg-surface-2 pl-9 pr-3 text-sm placeholder:text-text-muted focus-visible:outline-2 focus-visible:outline-focus"
      />
      {text === '' && (
        <kbd
          aria-hidden
          className="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 rounded border border-hairline bg-surface-2 px-1.5 text-[10px] text-text-muted"
        >
          Ctrl K
        </kbd>
      )}
      <div
        hidden={!expanded}
        className="absolute inset-x-0 top-full z-20 mt-1 rounded-xl border border-hairline bg-raised p-1.5 shadow-soft"
      >
        <ul id={listId} role="listbox" aria-label={t('searchResults')}>
          {items.map((it, i) => (
            <li
              key={it.symbol}
              id={`${listId}-${i}`}
              role="option"
              aria-selected={i === active}
              onPointerDown={(e) => e.preventDefault()} // keep the focus until the click
              onClick={() => go(it.symbol)}
              onPointerMove={() => setActive(i)}
              className={cn('cursor-pointer rounded-lg px-2.5 py-1.5 text-sm', i === active && 'bg-fill')}
            >
              <span className="font-semibold">{it.symbol}</span>
              <span className="block truncate text-xs text-text-muted">{it.shortName || it.name}</span>
            </li>
          ))}
        </ul>
        {items.length === 0 && (
          <p role="status" className="px-2.5 py-1.5 text-xs text-text-muted">
            {search.isError ? t('searchError') : ready && search.data ? t('searchEmpty') : t('searching')}
          </p>
        )}
      </div>
    </div>
  );
}
