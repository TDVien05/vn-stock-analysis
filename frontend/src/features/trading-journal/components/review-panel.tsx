'use client';

import { useMutation } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { AiDisclaimer, AiText } from '@/shared/components/ai';
import { Button, Panel } from '@/shared/components/ui';
import { reviewJournal } from '../api/journal-api';
import { errorKey } from '../lib/errors';

/** AI reading of the trading habits. It runs only on click and says first what is sent where. */
export function ReviewPanel({ className }: { className?: string }) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const review = useMutation({ mutationFn: () => reviewJournal(locale) });

  return (
    <Panel title={t('review.title')} className={className}>
      <p className="mt-2 text-xs text-text-muted">{t('review.privacy')}</p>
      <Button
        size="sm"
        variant="secondary"
        className="mt-3"
        disabled={review.isPending}
        onClick={() => review.mutate()}
      >
        {review.isPending ? t('review.running') : t('review.run')}
      </Button>
      {review.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {t(`errors.${errorKey(review.error)}`)}
        </p>
      )}
      {review.data && (
        <div className="mt-4">
          <AiText text={review.data.text} />
          <p className="mt-2 text-xs text-text-muted">{t('review.basis', { count: review.data.trades })}</p>
        </div>
      )}
      <AiDisclaimer className="mt-3" />
    </Panel>
  );
}
