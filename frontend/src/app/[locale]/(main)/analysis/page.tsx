import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { InsightView } from '@/features/insight';

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<{ symbol?: string | string[] }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'insight' });
  return { title: t('metaTitle') };
}

export default async function AnalysisPage({ params, searchParams }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { symbol } = await searchParams;
  const s = typeof symbol === 'string' ? symbol.toUpperCase() : undefined;
  return <InsightView initialSymbol={s} />;
}
