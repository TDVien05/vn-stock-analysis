'use client';

import { LineChart } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';

/** Opens the analysis tab for a symbol; used on the stock page. */
export function AnalysisLink({ symbol }: { symbol: string }) {
  const t = useTranslations('insight');
  return (
    <Link
      href={`/analysis?symbol=${encodeURIComponent(symbol)}`}
      className="inline-flex h-8 items-center gap-2 rounded-lg border border-hairline bg-surface px-3 text-xs font-medium hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
    >
      <LineChart aria-hidden className="size-4" />
      {t('link')}
    </Link>
  );
}
