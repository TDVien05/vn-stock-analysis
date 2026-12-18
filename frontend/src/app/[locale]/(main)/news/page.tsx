import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { NewsView } from '@/features/news';

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<{ symbol?: string | string[] }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'news.page' });
  return { title: t('title') };
}

export default async function NewsPage({ params, searchParams }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { symbol } = await searchParams;
  const s = typeof symbol === 'string' ? symbol.toUpperCase() : undefined;
  return <NewsView initialSymbol={s} />;
}
