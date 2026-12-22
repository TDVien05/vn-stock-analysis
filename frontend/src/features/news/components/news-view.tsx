'use client';

import { useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { useStreamingSymbols } from '@/features/stocks';
import { Link, useRouter } from '@/i18n/navigation';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, Input, Label, Panel, Skeleton } from '@/shared/components/ui';
import { NewsPanel } from './news-panel';

const SYMBOL_RE = /^[A-Z0-9]{1,12}$/;

/** The news page: type a symbol, see its recent news and ask for an AI summary. */
export function NewsView({ initialSymbol }: { initialSymbol?: string }) {
  const t = useTranslations('news.page');
  const router = useRouter();
  const start = initialSymbol && SYMBOL_RE.test(initialSymbol) ? initialSymbol : null;
  const [input, setInput] = useState(start ?? '');
  const [symbol, setSymbol] = useState<string | null>(start);
  const tracked = useStreamingSymbols();
  const loadError = useLoadError(tracked);

  const show = (raw: string) => {
    const s = raw.trim().toUpperCase();
    if (!SYMBOL_RE.test(s)) return;
    setInput(s);
    setSymbol(s);
    router.replace(`/news?symbol=${s}`);
  };
  const open = (e: FormEvent) => {
    e.preventDefault();
    show(input);
  };
  const quick = tracked.data ?? [];

  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>

      <form onSubmit={open} className="surface flex flex-wrap items-end gap-3 px-4 py-3">
        <div className="w-44">
          <Label htmlFor="news-symbol">{t('symbol')}</Label>
          <Input
            id="news-symbol"
            value={input}
            onChange={(e) => setInput(e.target.value.toUpperCase())}
            list="news-symbols"
            autoComplete="off"
            placeholder="FPT"
            maxLength={12}
            className="mt-1.5 uppercase"
          />
          <datalist id="news-symbols">
            {quick.map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        </div>
        <Button type="submit" disabled={!SYMBOL_RE.test(input.trim().toUpperCase())}>
          {t('open')}
        </Button>
      </form>

      {symbol ? (
        <>
          <NewsPanel key={symbol} symbol={symbol} title={t('panelTitle', { symbol })} />
          <p className="text-sm">
            <Link href={`/stocks/${symbol}`} className="underline underline-offset-2 hover:text-text">
              {t('stockLink', { symbol })}
            </Link>
          </p>
        </>
      ) : (
        <Panel title={t('pickerTitle')}>
          {tracked.data && (
            <p className="mt-2 text-xs text-text-muted">{quick.length > 0 ? t('pickerHint') : t('pickerEmpty')}</p>
          )}
          {loadError ? (
            <LoadError
              className="mt-3"
              onRetry={() => void tracked.refetch()}
              retrying={tracked.isFetching}
            />
          ) : !tracked.data ? (
            <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6">
              {Array.from({ length: 6 }, (_, i) => (
                <Skeleton key={i} className="h-9 w-full" />
              ))}
            </div>
          ) : (
            quick.length > 0 && (
              <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6">
                {quick.map((s) => (
                  <button
                    key={s}
                    type="button"
                    onClick={() => show(s)}
                    className="num rounded-lg border border-hairline bg-surface-2 px-2.5 py-2 text-left text-xs font-semibold text-text transition-colors hover:border-text-muted/50 hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
                  >
                    {s}
                  </button>
                ))}
              </div>
            )
          )}
        </Panel>
      )}
    </div>
  );
}
