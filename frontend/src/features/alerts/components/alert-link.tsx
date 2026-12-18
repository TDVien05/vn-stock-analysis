import { BellRing } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';

/** Opens the alert form with this symbol filled in. */
export function AlertLink({ symbol }: { symbol: string }) {
  const t = useTranslations('alerts');
  return (
    <Link
      href={`/alerts?symbol=${encodeURIComponent(symbol)}`}
      className="inline-flex h-8 items-center gap-2 rounded-lg border border-hairline bg-surface px-3 text-xs font-medium hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
    >
      <BellRing aria-hidden className="size-4" />
      {t('setFor')}
    </Link>
  );
}
