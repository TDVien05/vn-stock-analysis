'use client';

import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useRef, type ChangeEvent } from 'react';
import { Button, Panel } from '@/shared/components/ui';
import { importCsv, importErrorRows } from '../api/journal-api';
import { errorKey } from '../lib/errors';

const ROW_CODES = [
  'invalid_date',
  'future_date',
  'invalid_symbol',
  'unknown_symbol',
  'invalid_side',
  'invalid_price',
  'invalid_quantity',
  'invalid_number',
  'invalid_emotion',
  'too_long',
  'oversell',
] as const;

/** Two steps: choosing a file only checks it; a second click writes it. One bad row rejects the file. */
export function CsvImport({ onImported, onClose }: { onImported: () => void; onClose: () => void }) {
  const t = useTranslations('journal');
  const fileInput = useRef<HTMLInputElement>(null);
  const check = useMutation({ mutationFn: (file: File) => importCsv(file, true) });
  const write = useMutation({ mutationFn: (file: File) => importCsv(file, false), onSuccess: onImported });
  const busy = check.isPending || write.isPending;
  const error = write.error ?? check.error;
  const bad = importErrorRows(error);

  const pick = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = ''; // the same file can be chosen again after it was fixed
    if (!file) return;
    write.reset();
    check.mutate(file);
  };

  return (
    <Panel
      title={t('csv.importTitle')}
      action={
        <Button size="sm" variant="ghost" disabled={busy} onClick={onClose}>
          {t('csv.close')}
        </Button>
      }
    >
      <p className="mt-2 max-w-prose text-sm text-text-muted">{t('csv.help')}</p>
      <code className="mt-2 block overflow-x-auto rounded-lg bg-surface-2 px-3 py-2 text-xs whitespace-nowrap text-text">
        date, symbol, side, price, quantity, fee, tax, take_profit, stop_loss, emotion, tags, reason, review
      </code>
      <input
        ref={fileInput}
        type="file"
        accept=".csv,text/csv"
        className="sr-only"
        tabIndex={-1}
        aria-label={t('csv.choose')}
        onChange={pick}
      />
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <Button size="sm" variant="secondary" disabled={busy} onClick={() => fileInput.current?.click()}>
          {check.isPending ? t('csv.checking') : t('csv.choose')}
        </Button>
        {check.variables && <span className="text-sm text-text-muted">{check.variables.name}</span>}
      </div>

      {error && (
        <div role="alert" className="mt-4 text-sm text-danger">
          <p>{bad ? t('csv.rejected', { count: bad.count }) : t(`errors.${errorKey(error)}`)}</p>
          {bad && (
            <ul className="num mt-2 max-h-60 space-y-1 overflow-y-auto">
              {bad.rows.map((r, i) => (
                <li key={i}>
                  {t('csv.line', { line: r.line })}{' '}
                  {t(`csv.rowErrors.${ROW_CODES.find((c) => c === r.code) ?? 'other'}`)}
                </li>
              ))}
              {bad.count > bad.rows.length && <li>{t('csv.more', { count: bad.count - bad.rows.length })}</li>}
            </ul>
          )}
        </div>
      )}

      {write.data ? (
        <p role="status" className="mt-4 text-sm text-text">
          {t('csv.done', { added: write.data.added })}
        </p>
      ) : (
        check.data &&
        !error && (
          <div role="status" className="mt-4 space-y-3 text-sm text-text">
            <p>{t('csv.preview', { added: check.data.added, duplicates: check.data.duplicates })}</p>
            {check.data.added > 0 && (
              <Button size="sm" disabled={busy} onClick={() => write.mutate(check.variables)}>
                {write.isPending ? t('csv.importing') : t('csv.confirm', { added: check.data.added })}
              </Button>
            )}
          </div>
        )
      )}
    </Panel>
  );
}
