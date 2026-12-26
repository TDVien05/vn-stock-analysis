'use client';

import { Star } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { Button } from '@/shared/components/ui';
import { errorKey } from '../lib/errors';
import { useWatchlistActions, useWatchlists } from '../hooks/use-watchlists';

/**
 * Watch / unwatch one symbol on the stock page. Adds to the user's first list (creating "My list" on
 * first use) and removes from every list that has it. Lists are managed on /watchlist.
 */
export function WatchButton({ symbol }: { symbol: string }) {
  const t = useTranslations('watchlist');
  const { isAuthenticated, status } = useSession();
  const lists = useWatchlists();
  const a = useWatchlistActions();

  if (status === 'unknown') return null;
  if (!isAuthenticated) {
    return (
      <Link
        href={`/login?next=${encodeURIComponent(`/stocks/${symbol}`)}`}
        className="inline-flex h-8 items-center gap-2 rounded-lg bg-fill px-3 text-xs font-medium hover:bg-surface-2 focus-visible:outline-2 focus-visible:outline-focus"
      >
        <Star aria-hidden className="size-4" />
        {t('signInToWatch')}
      </Link>
    );
  }

  const holding = (lists.data ?? []).filter((l) => l.symbols.some((s) => s.symbol === symbol));
  const watching = holding.length > 0;
  // Without the lists it is not known whether the symbol is watched, nor where to add it.
  const busy = !lists.data || a.add.isPending || a.create.isPending || a.removeSymbol.isPending;
  const error = a.add.error ?? a.create.error ?? a.removeSymbol.error;

  const toggle = async () => {
    if (watching) {
      for (const l of holding) await a.removeSymbol.mutateAsync({ id: l.id, symbol });
      return;
    }
    const target = lists.data?.[0] ?? (await a.create.mutateAsync(t('defaultName')));
    await a.add.mutateAsync({ id: target.id, symbol });
  };

  return (
    <div className="flex items-center gap-2">
      <Button
        variant="secondary"
        size="sm"
        aria-pressed={watching}
        disabled={busy}
        onClick={() => void toggle().catch(() => undefined)}
      >
        <Star aria-hidden className="size-4" fill={watching ? 'currentColor' : 'none'} />
        {watching ? t('watching') : t('watch')}
      </Button>
      {error && (
        <span role="alert" className="text-xs text-danger">
          {t(`errors.${errorKey(error)}`)}
        </span>
      )}
    </div>
  );
}
