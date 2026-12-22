import type { Metadata } from 'next';
import { getTranslations, setRequestLocale } from 'next-intl/server';
import { notFound } from 'next/navigation';

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'common.notFound' });
  return { title: t('title') };
}

/** Any path no other route answers. Without it Next.js shows its own English page, outside the locale layout. */
export default async function UnknownPage({ params }: Props) {
  setRequestLocale((await params).locale);
  notFound();
}
