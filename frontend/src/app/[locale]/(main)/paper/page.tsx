import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { PaperView } from '@/features/paper-trading';

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'paper' });
  return { title: t('title') };
}

export default async function PaperPage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  return <PaperView />;
}
