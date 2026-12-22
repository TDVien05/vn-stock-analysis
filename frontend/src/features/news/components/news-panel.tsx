'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { AiDisclaimer, AiText } from '@/shared/components/ai';
import { Button, Panel, Skeleton } from '@/shared/components/ui';
import { formatDate } from '@/shared/utils/format';
import { useNews, useNewsSummary } from '../hooks/use-news';
import { errorKey } from '../lib/errors';
import type { Article } from '../types';

/**
 * Recent news about a symbol found by a web search, with an AI summary on request. Only the title,
 * snippet and a link to the publisher are shown: the article itself stays on the publisher's site.
 */
export function NewsPanel({ symbol, title }: { symbol: string; title?: string }) {
  const t = useTranslations('news');
  const heading = title ?? t('title');
  const { isAuthenticated, status } = useSession();
  const q = useNews(symbol, isAuthenticated);

  if (!isAuthenticated) {
    return (
      <Panel title={heading}>
        {status === 'unknown' ? (
          <Skeleton className="mt-4 h-24 w-full" />
        ) : (
          <p className="mt-3 text-sm text-text-muted">{t('loginRequired')}</p>
        )}
      </Panel>
    );
  }
  if (q.isLoading) {
    return (
      <Panel title={heading}>
        <p className="mt-3 text-xs text-text-muted">{t('searching')}</p>
        <Skeleton className="mt-3 h-40 w-full" />
      </Panel>
    );
  }
  if (q.error) {
    const key = errorKey(q.error);
    const off = key === 'news_not_configured'; // how the site is set up, not a failure
    return (
      <Panel title={heading}>
        <p role={off ? 'status' : 'alert'} className={`mt-3 text-sm ${off ? 'text-text-muted' : 'text-danger'}`}>
          {t(`errors.${key}`)}
        </p>
      </Panel>
    );
  }
  const list = q.data?.articles ?? [];
  if (list.length === 0) {
    return (
      <Panel title={heading}>
        <p className="mt-3 text-sm text-text-muted">{t('empty')}</p>
      </Panel>
    );
  }
  return (
    <Panel title={heading}>
      <ul className="mt-3 divide-y divide-hairline">
        {list.map((a) => (
          <li key={a.url} className="py-3 first:pt-0">
            <ArticleItem a={a} />
          </li>
        ))}
      </ul>
      <p className="mt-1 text-xs text-text-muted">{t('sourceNote')}</p>
      <NewsSummary symbol={symbol} />
    </Panel>
  );
}

function ArticleDate({ a }: { a: Article }) {
  const locale = useLocale();
  if (a.publishedAt) {
    return <time dateTime={a.publishedAt}>{formatDate(locale, a.publishedAt, { dateStyle: 'medium' })}</time>;
  }
  return a.dateText ? <span>{a.dateText}</span> : null;
}

function ArticleItem({ a }: { a: Article }) {
  return (
    <article>
      <a
        href={a.url}
        target="_blank"
        rel="noopener noreferrer nofollow"
        className="text-sm font-medium hover:underline"
      >
        {a.title}
      </a>
      <p className="num mt-0.5 text-xs text-text-muted">
        {a.source}
        {(a.publishedAt || a.dateText) && <> · <ArticleDate a={a} /></>}
      </p>
      {a.snippet && <p className="mt-1 line-clamp-2 text-sm text-text-muted">{a.snippet}</p>}
    </article>
  );
}

function NewsSummary({ symbol }: { symbol: string }) {
  const t = useTranslations('news.summary');
  const tn = useTranslations('news');
  const locale = useLocale();
  const s = useNewsSummary(symbol);
  return (
    <div className="mt-4 border-t border-hairline pt-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h3 className="text-sm font-medium">{t('title')}</h3>
        <Button variant="secondary" size="sm" disabled={s.isPending} onClick={() => s.mutate()}>
          {s.isPending ? t('running') : s.data ? t('again') : t('run')}
        </Button>
      </div>
      {s.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {tn(`errors.${errorKey(s.error)}`)}
        </p>
      )}
      {s.data && (
        <div className="mt-3 space-y-3">
          <AiText text={s.data.text} />
          <ol className="space-y-1 text-xs text-text-muted">
            {s.data.sources.map((a, i) => (
              <li key={a.url}>
                <span className="num">[{i + 1}]</span>{' '}
                <a href={a.url} target="_blank" rel="noopener noreferrer nofollow" className="hover:underline">
                  {a.title}
                </a>{' '}
                · {a.source}
              </li>
            ))}
          </ol>
          <p className="text-xs text-text-muted">
            {t('meta', {
              model: s.data.model,
              date: formatDate(locale, s.data.generatedAt, { dateStyle: 'medium', timeStyle: 'short' }),
            })}
          </p>
        </div>
      )}
      <AiDisclaimer className="mt-3" />
    </div>
  );
}
