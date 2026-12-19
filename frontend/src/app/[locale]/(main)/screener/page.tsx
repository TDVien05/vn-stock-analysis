import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { ScreenerView } from '@/features/screener';

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'screener' });
  return { title: t('title') };
}

export default async function ScreenerPage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  return <ScreenerView />;
}
