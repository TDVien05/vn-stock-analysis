import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { setRequestLocale } from 'next-intl/server';
import { AlertLink } from '@/features/alerts';
import { AnalysisLink } from '@/features/insight';
import { NewsPanel } from '@/features/news';
import { CompanyPanel, EventsPanel, StockView } from '@/features/stocks';
import { WatchButton } from '@/features/watchlist';

type Props = { params: Promise<{ locale: string; symbol: string }> };

const SYMBOL_RE = /^[A-Z0-9]{1,20}$/;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { symbol } = await params;
  return { title: decodeURIComponent(symbol).toUpperCase() };
}

export default async function StockPage({ params }: Props) {
  const { locale, symbol } = await params;
  setRequestLocale(locale);
  const upper = decodeURIComponent(symbol).toUpperCase();
  if (!SYMBOL_RE.test(upper)) notFound();
  // The features do not import each other: the page puts the news panel under the stock
  // view and links to the analysis tab.
  return (
    <div className="space-y-5">
      <StockView
        symbol={upper}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <AnalysisLink symbol={upper} />
            <AlertLink symbol={upper} />
            <WatchButton symbol={upper} />
          </div>
        }
      />
      <CompanyPanel symbol={upper} />
      <EventsPanel symbol={upper} />
      <NewsPanel symbol={upper} />
    </div>
  );
}
