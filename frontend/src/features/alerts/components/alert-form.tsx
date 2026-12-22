'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { useStreamingSymbols } from '@/features/stocks';
import { Button, Input, Label, Panel, Select } from '@/shared/components/ui';
import { useAlertActions } from '../hooks/use-alerts';
import { errorKey } from '../lib/errors';
import { parseThreshold } from '../lib/threshold';
import { KINDS, type AlertKind } from '../types';

export function AlertForm({ initialSymbol = '', emailEnabled }: {
  initialSymbol?: string;
  /** Undefined until the server has said so. */
  emailEnabled?: boolean;
}) {
  const t = useTranslations('alerts');
  const locale = useLocale();
  const { create } = useAlertActions();
  const tracked = useStreamingSymbols();
  const [symbol, setSymbol] = useState(initialSymbol);
  const [kind, setKind] = useState<AlertKind>('price_above');
  const [text, setText] = useState('');
  const [email, setEmail] = useState(false);
  const [invalid, setInvalid] = useState<'symbol' | 'threshold' | null>(null);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const threshold = parseThreshold(kind, text);
    const bad = !symbol.trim() ? 'symbol' : threshold === null ? 'threshold' : null;
    setInvalid(bad);
    if (bad || threshold === null) {
      create.reset();
      return;
    }
    create.mutate(
      { symbol: symbol.trim().toUpperCase(), kind, threshold, email, locale },
      { onSuccess: () => setText('') },
    );
  };

  const message = invalid ? t(`form.invalid.${invalid}`) : create.error ? t(`errors.${errorKey(create.error)}`) : null;

  return (
    <Panel title={t('form.title')}>
      <form onSubmit={submit} className="mt-4 space-y-4" noValidate>
        <div>
          <Label htmlFor="a-symbol">{t('form.symbol')}</Label>
          <Input
            id="a-symbol"
            value={symbol}
            onChange={(e) => setSymbol(e.target.value)}
            list="a-symbols"
            maxLength={12}
            autoComplete="off"
            invalid={invalid === 'symbol'}
            className="mt-1.5 uppercase"
          />
          <datalist id="a-symbols">
            {tracked.data?.map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        </div>
        <div>
          <Label htmlFor="a-kind">{t('form.kind')}</Label>
          <Select
            id="a-kind"
            value={kind}
            onChange={(e) => {
              setKind(e.target.value as AlertKind);
              setText('');
              setInvalid(null);
            }}
            wrapperClassName="mt-1.5"
          >
            {KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`kind.${k}`)}
              </option>
            ))}
          </Select>
        </div>
        {kind !== 'news' && (
          <div>
            <Label htmlFor="a-threshold">{t(kind === 'volume_spike' ? 'form.multiple' : 'form.price')}</Label>
            <Input
              id="a-threshold"
              inputMode="decimal"
              value={text}
              onChange={(e) => setText(e.target.value)}
              autoComplete="off"
              invalid={invalid === 'threshold'}
              aria-describedby="a-hint"
              className="num mt-1.5"
            />
          </div>
        )}
        <p id="a-hint" className="text-xs text-text-muted">
          {t(`hint.${kind}`)}
        </p>
        <div>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={email}
              disabled={!emailEnabled}
              onChange={(e) => setEmail(e.target.checked)}
              className="size-4 accent-primary disabled:opacity-50"
            />
            {t('form.email')}
          </label>
          {emailEnabled === false && <p className="mt-1 text-xs text-text-muted">{t('form.emailOff')}</p>}
        </div>
        {message && (
          <p role="alert" className="text-sm text-danger">
            {message}
          </p>
        )}
        <Button type="submit" disabled={create.isPending} className="w-full">
          {t('form.submit')}
        </Button>
      </form>
    </Panel>
  );
}
