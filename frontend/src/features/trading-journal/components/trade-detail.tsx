'use client';

import { ImagePlus, X } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useRef } from 'react';
import { ConfirmDelete } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { useImageBlob, useJournalActions } from '../hooks/use-journal';
import { errorKey } from '../lib/errors';
import type { Trade } from '../types';

/** A private image: fetched with the access token, shown through a temporary object URL. */
function TradeImage({ tradeId, imageId, onRemove }: { tradeId: string; imageId: string; onRemove: () => unknown }) {
  const t = useTranslations('journal.images');
  const blob = useImageBlob(tradeId, imageId);
  const link = useRef<HTMLAnchorElement>(null);
  const image = useRef<HTMLImageElement>(null);

  // The object URL is written straight to the elements and lives as long as this effect.
  useEffect(() => {
    if (!blob.data || !link.current || !image.current) return;
    const url = URL.createObjectURL(blob.data);
    link.current.href = url;
    image.current.src = url;
    return () => URL.revokeObjectURL(url);
  }, [blob.data]);

  return (
    <div className="relative min-w-40">
      {blob.data ? (
        <a ref={link} target="_blank" rel="noopener">
          {/* eslint-disable-next-line @next/next/no-img-element -- object URL, nothing for next/image to optimize */}
          <img ref={image} alt={t('alt')} className="h-28 rounded-lg border border-hairline object-cover" />
        </a>
      ) : (
        <span className="grid h-28 w-40 place-items-center rounded-lg border border-hairline text-xs text-text-muted">
          {blob.isError ? t('failed') : '…'}
        </span>
      )}
      <div className="absolute right-1 top-1">
        <ConfirmDelete
          onConfirm={onRemove}
          aria-label={t('remove')}
          title={t('remove')}
          className="grid size-6 place-items-center rounded-md bg-bg/80 text-text focus-visible:outline-2 focus-visible:outline-focus"
        >
          <X aria-hidden className="size-3.5" />
        </ConfirmDelete>
      </div>
    </div>
  );
}

/** Notes, plan and chart screenshots of one trade. */
export function TradeDetail({ trade }: { trade: Trade }) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const actions = useJournalActions();
  const addInput = useRef<HTMLInputElement>(null);
  const error = actions.addImage.error ?? actions.removeImage.error;
  const money = (v: number) => `${formatNumber(locale, v)} ₫`;
  const facts: [string, string][] = [
    [t('form.fee'), money(trade.fee)],
    [t('form.tax'), money(trade.tax)],
  ];
  if (trade.stopLoss !== null) facts.push([t('form.stopLoss'), money(trade.stopLoss)]);
  if (trade.takeProfit !== null) facts.push([t('form.takeProfit'), money(trade.takeProfit)]);
  if (trade.emotion) facts.push([t('form.emotion'), t(`emotion.${trade.emotion}`)]);
  const notes = [
    [t('form.reason'), trade.reason],
    [t('form.review'), trade.review],
  ].filter(([, v]) => v);

  return (
    <div className="space-y-3 py-3 text-sm">
      <dl className="num flex flex-wrap gap-x-6 gap-y-2">
        {facts.map(([k, v]) => (
          <div key={k}>
            <dt className="text-xs text-text-muted">{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      {notes.map(([k, v]) => (
        <div key={k}>
          <p className="text-xs text-text-muted">{k}</p>
          <p className="whitespace-pre-wrap">{v}</p>
        </div>
      ))}
      <div className="flex flex-wrap items-center gap-3">
        {trade.images.map((i) => (
          <TradeImage
            key={i.id}
            tradeId={trade.id}
            imageId={i.id}
            onRemove={() =>
              actions.removeImage.mutateAsync(
                { id: trade.id, imageId: i.id },
                { onSuccess: () => addInput.current?.focus() },
              )
            }
          />
        ))}
        <label className="inline-flex cursor-pointer items-center gap-2 rounded-lg border border-dashed border-hairline px-3 py-2 text-xs text-text-muted focus-within:outline-2 focus-within:outline-focus hover:text-text">
          <ImagePlus aria-hidden className="size-4" />
          {actions.addImage.isPending ? t('images.uploading') : t('images.add')}
          <input
            ref={addInput}
            type="file"
            accept="image/png,image/jpeg,image/webp"
            className="sr-only"
            disabled={actions.addImage.isPending}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) actions.addImage.mutate({ id: trade.id, file });
              e.target.value = '';
            }}
          />
        </label>
      </div>
      {error && (
        <p role="alert" className="text-danger">
          {t(`errors.${errorKey(error)}`)}
        </p>
      )}
    </div>
  );
}
