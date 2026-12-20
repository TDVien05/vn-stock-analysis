'use client';

import { ChevronDown, Trash2 } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useRef, useState } from 'react';
import { AiDisclaimer } from '@/shared/components/ai';
import { Button, Panel, Skeleton } from '@/shared/components/ui';
import { formatDate } from '@/shared/utils/format';
import { useDeleteSaved, useSavedChart, useSavedList, useSavedReading } from '../hooks/use-insight';
import type { SavedItem, SavedReading } from '../types';
import { DroppedNotice } from './ask-panel';
import { CriteriaList } from './criteria-list';
import { ReadingNumbers } from './reading-numbers';
import { ReadingSections } from './reading-sections';

const when = (locale: string, iso: string) =>
  formatDate(locale, iso, { dateStyle: 'medium', timeStyle: 'short' });

/** The chart as it was when the reading was made: a private picture, fetched with the access token. */
function ChartPicture({ saved }: { saved: SavedReading }) {
  const t = useTranslations('insight.saved.chart');
  const locale = useLocale();
  const blob = useSavedChart(saved.id, saved.hasChart);
  const image = useRef<HTMLImageElement>(null);

  // The object URL is written straight to the element and lives as long as this effect.
  useEffect(() => {
    if (!blob.data || !image.current) return;
    const url = URL.createObjectURL(blob.data);
    image.current.src = url;
    return () => URL.revokeObjectURL(url);
  }, [blob.data]);

  return (
    <section aria-label={t('title')}>
      <h4 className="text-sm font-medium">{t('title')}</h4>
      {!saved.hasChart ? (
        <p className="mt-1 text-xs text-text-muted">{t('none')}</p>
      ) : blob.data ? (
        <>
          {/* eslint-disable-next-line @next/next/no-img-element -- object URL, nothing for next/image to optimize */}
          <img
            ref={image}
            alt={t('alt', { symbol: saved.symbol })}
            className="mt-2 w-full rounded-lg border border-hairline"
          />
          {saved.chartCapturedAt && (
            <p className="mt-1 text-xs text-text-muted">
              {t('taken', { date: when(locale, saved.chartCapturedAt) })}
            </p>
          )}
        </>
      ) : blob.isError ? (
        <p className="mt-1 text-xs text-text-muted">{t('failed')}</p>
      ) : (
        <Skeleton className="mt-2 h-40 w-full" />
      )}
    </section>
  );
}

/** One saved reading: the text, the numbers it was written from, the grades then, and the chart picture. */
function SavedDetail({ id }: { id: string }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const q = useSavedReading(id);
  if (q.isLoading) return <Skeleton className="mt-3 h-40 w-full" />;
  if (!q.data) {
    return (
      <p role="alert" className="mt-3 text-sm text-text-muted">
        {t('saved.errorOne')}
      </p>
    );
  }
  const r = q.data;
  return (
    <div className="mt-3 space-y-4">
      <ReadingSections text={r.text} headings={r.sections} />
      {r.droppedParts > 0 && <DroppedNotice count={r.droppedParts} />}
      <p className="text-xs text-text-muted">
        {t('reading.meta', { model: r.model, date: when(locale, r.generatedAt) })}
      </p>
      {r.technical && <ReadingNumbers technical={r.technical} generatedAt={r.generatedAt} />}
      <CriteriaList style={r.style} criteria={r.criteria} />
      <ChartPicture saved={r} />
      <AiDisclaimer />
    </div>
  );
}

function SavedRow({ item }: { item: SavedItem }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const [open, setOpen] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const del = useDeleteSaved();
  const bin = useRef<HTMLButtonElement>(null);
  const yes = useRef<HTMLButtonElement>(null);
  const toBin = useRef(false); // the bin button is back after a cancel: focus it again
  // The button under the keyboard is replaced when asking and when closing; keep focus on the next control.
  useEffect(() => {
    if (confirm) yes.current?.focus();
    else if (toBin.current) {
      toBin.current = false;
      bin.current?.focus();
    }
  }, [confirm]);
  const close = () => {
    toBin.current = true;
    setConfirm(false);
  };
  return (
    <li className="py-3">
      <div className="flex items-center gap-2">
        <button
          type="button"
          aria-expanded={open}
          onClick={() => setOpen((o) => !o)}
          className="flex min-w-0 flex-1 items-center gap-2 rounded-md text-left text-sm focus-visible:outline-2 focus-visible:outline-focus"
        >
          <ChevronDown
            aria-hidden
            className={`size-4 shrink-0 transition-transform ${open ? '' : '-rotate-90'}`}
          />
          <span className="num font-medium">{when(locale, item.generatedAt)}</span>
          <span className="truncate text-text-muted">
            {t(`styles.${item.style}.label`)}
            {item.margin && ` · ${t('saved.withMargin')}`}
            {item.verdict && ` · ${t(`saved.verdict.${item.verdict}`)}`}
            {item.hasChart && ` · ${t('saved.hasChart')}`}
          </span>
        </button>
        {confirm ? (
          <>
            <Button
              ref={yes}
              size="sm"
              variant="secondary"
              className="text-danger"
              onClick={() => del.mutate(item.id, { onSettled: close })}
            >
              {t('saved.confirmDelete')}
            </Button>
            <Button size="sm" variant="ghost" onClick={close}>
              {t('saved.cancel')}
            </Button>
          </>
        ) : (
          <button
            ref={bin}
            type="button"
            aria-label={t('saved.delete', { date: when(locale, item.generatedAt) })}
            title={t('saved.delete', { date: when(locale, item.generatedAt) })}
            onClick={() => setConfirm(true)}
            className="grid size-8 place-items-center rounded-md text-text-muted hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
          >
            <Trash2 aria-hidden className="size-4" />
          </button>
        )}
      </div>
      {del.isError && (
        <p role="alert" className="mt-1 text-xs text-danger">
          {t('saved.deleteFailed')}
        </p>
      )}
      {open && <SavedDetail id={item.id} />}
    </li>
  );
}

/** The signed-in user's kept readings of this symbol: each reading comes with the chart as it was. */
export function SavedPanel({ symbol }: { symbol: string }) {
  const t = useTranslations('insight.saved');
  const list = useSavedList(symbol);
  return (
    <Panel title={t('title')}>
      <p className="mt-1 text-xs text-text-muted">{t('note')}</p>
      {list.isLoading ? (
        <Skeleton className="mt-3 h-16 w-full" />
      ) : list.isError ? (
        <p role="alert" className="mt-3 text-sm text-text-muted">
          {t('error')}
        </p>
      ) : list.data && list.data.length > 0 ? (
        <ul className="mt-2 divide-y divide-hairline">
          {list.data.map((r) => (
            <SavedRow key={r.id} item={r} />
          ))}
        </ul>
      ) : (
        <p className="mt-3 text-sm text-text-muted">{t('empty')}</p>
      )}
    </Panel>
  );
}
