'use client';

import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';
import { Button } from '@/shared/components/ui';

/** A page or its layout failed to render. `retry` fetches and renders it again (`reset` would not fetch). */
export default function ErrorPage({ retry }: { error: unknown; retry: () => void }) {
  const t = useTranslations('common');
  return (
    <main className="mx-auto max-w-xl space-y-3 px-4 py-20">
      <h1 className="text-xl font-semibold tracking-tight">{t('crash.title')}</h1>
      <p role="alert" className="text-sm text-text-muted">
        {t('crash.message')}
      </p>
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm font-medium">
        <Button variant="secondary" onClick={retry}>
          {t('loadError.retry')}
        </Button>
        <Link
          href="/dashboard"
          className="underline underline-offset-4 focus-visible:outline-2 focus-visible:outline-focus"
        >
          {t('toDashboard')}
        </Link>
      </div>
    </main>
  );
}
