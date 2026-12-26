import { getTranslations } from 'next-intl/server';
import { Link } from '@/i18n/navigation';

const link = 'underline underline-offset-4 focus-visible:outline-2 focus-visible:outline-focus';

/** Inside the app shell, so the sidebar and the search stay at hand. */
export default async function NotFound() {
  const t = await getTranslations('common');
  return (
    <div className="space-y-3 py-10">
      <h1 className="text-xl font-semibold tracking-tight">{t('notFound.title')}</h1>
      <p className="text-sm text-text-muted">{t('notFound.message')}</p>
      <p className="flex flex-wrap gap-x-6 gap-y-2 text-sm font-medium">
        <Link href="/dashboard" className={link}>
          {t('toDashboard')}
        </Link>
        <Link href="/stocks" className={link}>
          {t('notFound.stocks')}
        </Link>
      </p>
    </div>
  );
}
