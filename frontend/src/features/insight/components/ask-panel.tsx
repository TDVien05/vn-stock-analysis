'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { useSession } from '@/features/auth';
import { AiDisclaimer, AiText } from '@/shared/components/ai';
import { Button, Label, Panel } from '@/shared/components/ui';
import { formatDate } from '@/shared/utils/format';
import { useAsk } from '../hooks/use-insight';
import { errorKey } from '../lib/format';
import type { Answer } from '../types';

const EXAMPLES = ['trend', 'index', 'risk'] as const;
const MAX = 500;

/**
 * Questions about one symbol, answered from the numbers on this page. Each question stands alone (the model
 * does not see the earlier ones) and nothing is stored: the list is gone when the page is left.
 */
export function AskPanel({ symbol, className }: { symbol: string; className?: string }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const { isAuthenticated } = useSession();
  const [text, setText] = useState('');
  const [answers, setAnswers] = useState<Answer[]>([]);
  const ask = useAsk(symbol);
  const question = text.trim();

  const send = (e: FormEvent) => {
    e.preventDefault();
    if (!question || ask.isPending) return;
    ask.mutate(question, {
      onSuccess: (a) => {
        setAnswers((list) => [a, ...list]);
        // Keep what was typed while waiting.
        setText((now) => (now.trim() === question ? '' : now));
      },
    });
  };

  return (
    <Panel title={t('ask.title', { symbol })} className={className}>
      <p className="mt-2 text-xs text-text-muted">{t('ask.hint')}</p>
      {isAuthenticated ? (
        <form onSubmit={send} className="mt-3 space-y-2">
          <Label htmlFor="insight-question">{t('ask.label')}</Label>
          <textarea
            id="insight-question"
            rows={2}
            maxLength={MAX}
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={t('ask.placeholder', { symbol })}
            className="w-full rounded-lg border border-hairline bg-surface-2 px-3 py-2 text-sm text-text placeholder:text-text-muted focus-visible:outline-2 focus-visible:outline-focus"
          />
          <div className="flex flex-wrap items-center gap-2">
            {EXAMPLES.map((k) => (
              <Button
                key={k}
                type="button"
                size="sm"
                variant="secondary"
                onClick={() => setText(t(`ask.examples.${k}`, { symbol }))}
              >
                {t(`ask.examples.${k}`, { symbol })}
              </Button>
            ))}
            <Button type="submit" size="sm" className="ml-auto" disabled={!question || ask.isPending}>
              {ask.isPending ? t('ask.sending') : t('ask.send')}
            </Button>
          </div>
        </form>
      ) : (
        <p className="mt-3 text-sm text-text-muted">{t('ask.loginRequired')}</p>
      )}
      {ask.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {t(`errors.${errorKey(ask.error)}`)}
        </p>
      )}
      <ul aria-live="polite" className="mt-3 divide-y divide-hairline">
        {answers.map((a) => (
          <li key={a.generatedAt} className="space-y-2 py-4">
            <p className="whitespace-pre-line break-words text-sm font-medium">{a.question}</p>
            <AiText text={a.answer} className="break-words text-text-muted" />
            {a.droppedParts > 0 && <DroppedNotice count={a.droppedParts} />}
            <p className="text-xs text-text-muted">
              {t('reading.meta', {
                model: a.model,
                date: formatDate(locale, a.generatedAt, { dateStyle: 'medium', timeStyle: 'short' }),
              })}
            </p>
          </li>
        ))}
      </ul>
      <AiDisclaimer className="mt-2" />
    </Panel>
  );
}

/** Says that some lines of an AI text were removed because their numbers did not match the data. */
export function DroppedNotice({ count }: { count: number }) {
  const t = useTranslations('insight.reading');
  return <p className="text-sm text-text">{t('dropped', { count })}</p>;
}
