'use client';

import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';

/** Opens the analysis tab for a symbol; used on the stock page. */
export function AnalysisLink({ symbol }: { symbol: string }) {
  const t = useTranslations('insight');
  return (
    <Link
      href={`/analysis?symbol=${encodeURIComponent(symbol)}`}
      className="inline-flex h-7 items-center rounded-lg border border-hairline px-2.5 text-xs font-medium text-text-muted transition-colors duration-150 hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
    >
      {t('link')}
    </Link>
  );
}
