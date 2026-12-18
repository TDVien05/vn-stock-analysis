import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { AlertsView } from '@/features/alerts';

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<{ symbol?: string | string[] }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'alerts' });
  return { title: t('title') };
}

export default async function AlertsPage({ params, searchParams }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { symbol } = await searchParams;
  return <AlertsView initialSymbol={typeof symbol === 'string' ? symbol.toUpperCase().slice(0, 12) : undefined} />;
}
