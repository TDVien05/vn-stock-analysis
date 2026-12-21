'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useRef, type ChangeEvent } from 'react';
import { useSession } from '@/features/auth';
import { Button, Panel, Skeleton } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { getCompanyTemplate, importCompanies, importErrorRows } from '../api/stocks-api';

const ROW_CODES = [
  'invalid_symbol',
  'unknown_symbol',
  'duplicate_symbol',
  'invalid_sector',
  'invalid_shares',
  'invalid_leaders',
  'invalid_shareholders',
  'empty_row',
  'too_many_columns',
] as const;
const ERROR_CODES = [
  'import_header',
  'import_unreadable',
  'import_too_many_rows',
  'catalog_unavailable',
  'forbidden',
] as const;

const codeBlock =
  'mt-1 block overflow-x-auto rounded-lg bg-surface-2 px-3 py-2 text-xs whitespace-nowrap text-text';

/** Admin page body: fill-in help, the template, and a two-step CSV import (check, then write). */
export function CompanyImport() {
  const t = useTranslations('adminCompany');
  const locale = useLocale();
  const { user, status } = useSession();
  const client = useQueryClient();
  const fileInput = useRef<HTMLInputElement>(null);
  const confirmBtn = useRef<HTMLButtonElement>(null);
  const alertBox = useRef<HTMLDivElement>(null);
  const doneBox = useRef<HTMLParagraphElement>(null);
  const check = useMutation({ mutationFn: (file: File) => importCompanies(file, true) });
  const write = useMutation({
    mutationFn: (file: File) => importCompanies(file, false),
    onSuccess: () => {
      for (const key of ['company', 'market', 'board']) void client.invalidateQueries({ queryKey: [key] });
    },
  });
  const template = useMutation({
    mutationFn: () => getCompanyTemplate(locale),
    onSuccess: (blob) => {
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'company-profiles.csv';
      a.click();
      URL.revokeObjectURL(url);
    },
  });
  const busy = check.isPending || write.isPending;
  const error = write.error ?? check.error;
  const bad = importErrorRows(error);

  // Move the focus to what the last step produced.
  useEffect(() => {
    if (check.isSuccess && !write.isSuccess) confirmBtn.current?.focus();
  }, [check.isSuccess, write.isSuccess]);
  useEffect(() => {
    if (check.isError || write.isError) alertBox.current?.focus();
  }, [check.isError, write.isError]);
  useEffect(() => {
    if (write.isSuccess) doneBox.current?.focus();
  }, [write.isSuccess]);

  if (status === 'unknown') return <Skeleton className="h-40 w-full" />;
  if (user?.role !== 'admin') {
    return (
      <Panel title={t('title')}>
        <p className="mt-3 text-sm text-text-muted">{t('forbidden')}</p>
      </Panel>
    );
  }

  const pick = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = ''; // the same file can be chosen again after it was fixed
    if (!file) return;
    write.reset();
    check.mutate(file);
  };
  const errorCode = (e: unknown) =>
    e instanceof ApiError ? (ERROR_CODES.find((c) => c === e.code) ?? 'unknown') : 'unknown';

  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>

      <Panel title={t('howTitle')}>
        <ul className="mt-3 space-y-1.5 text-sm text-text-muted">
          {(['colSymbol', 'colSector', 'colShares', 'colLeaders', 'colShareholders'] as const).map((k) => (
            <li key={k}>{t(k)}</li>
          ))}
        </ul>
        <code className={codeBlock}>Nguyễn Văn A - Chủ tịch HĐQT; Trần Thị B - Tổng giám đốc</code>
        <code className={codeBlock}>Công ty X: 12,5%; Nguyễn Văn C: 5</code>
        <p className="mt-3 text-sm text-text-muted">{t('quoteNote')}</p>
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            variant="secondary"
            disabled={template.isPending}
            onClick={() => template.mutate()}
          >
            {t('template')}
          </Button>
          {template.isError && (
            <span role="alert" className="text-sm text-danger">
              {t(`errors.${errorCode(template.error)}`)}
            </span>
          )}
        </div>
      </Panel>

      <Panel title={t('importTitle')}>
        <input
          ref={fileInput}
          type="file"
          accept=".csv,text/csv"
          className="sr-only"
          tabIndex={-1}
          aria-label={t('choose')}
          onChange={pick}
        />
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <Button size="sm" variant="secondary" disabled={busy} onClick={() => fileInput.current?.click()}>
            {check.isPending ? t('checking') : t('choose')}
          </Button>
          {check.variables && (
            <span className="break-all text-sm text-text-muted">{check.variables.name}</span>
          )}
        </div>

        {error && (
          <div ref={alertBox} role="alert" tabIndex={-1} className="mt-4 text-sm text-danger outline-none">
            <p>{bad ? t('rejected', { count: bad.count }) : t(`errors.${errorCode(error)}`)}</p>
            {bad && (
              <ul className="num mt-2 max-h-60 space-y-1 overflow-y-auto">
                {bad.rows.map((r, i) => (
                  <li key={i}>
                    {t('line', { line: r.line })}{' '}
                    {t(`rowErrors.${ROW_CODES.find((c) => c === r.code) ?? 'other'}`)}
                  </li>
                ))}
                {bad.count > bad.rows.length && <li>{t('more', { count: bad.count - bad.rows.length })}</li>}
              </ul>
            )}
          </div>
        )}

        {write.data ? (
          <p ref={doneBox} role="status" tabIndex={-1} className="mt-4 text-sm text-text outline-none">
            {t('done', { rows: write.data.rows })}
          </p>
        ) : (
          check.data &&
          !error && (
            <div role="status" className="mt-4 space-y-3 text-sm text-text">
              <p>{t('valid', { rows: check.data.rows })}</p>
              {check.data.rows > 0 && (
                <Button
                  ref={confirmBtn}
                  size="sm"
                  disabled={busy}
                  onClick={() => write.mutate(check.variables)}
                >
                  {write.isPending ? t('importing') : t('confirm', { rows: check.data.rows })}
                </Button>
              )}
            </div>
          )
        )}
      </Panel>
    </div>
  );
}
