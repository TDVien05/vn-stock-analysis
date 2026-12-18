'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState, type FormEvent, type ReactNode } from 'react';
import { Button, Input, Label, Panel, Segmented, Select } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { errorKey } from '../lib/errors';
import { defaultCharges, parseWhole } from '../lib/money';
import { EMOTIONS, type Trade, type TradeInput } from '../types';

const area =
  'mt-1.5 w-full rounded-lg border border-hairline bg-surface-2 px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-focus';

/** Today in Vietnam, the form's default and latest trade date. */
const today = () => new Date(Date.now() + 7 * 3600 * 1000).toISOString().slice(0, 10);

const text = (n: number | null | undefined) => (n === null || n === undefined ? '' : String(n));

function Field({ id, label, hint, children }: { id: string; label: string; hint?: string; children: ReactNode }) {
  return (
    <div>
      <Label htmlFor={id}>{label}</Label>
      {children}
      {hint && <p className="num mt-1 text-xs text-text-muted">{hint}</p>}
    </div>
  );
}

export function TradeForm({
  trade,
  symbols,
  pending,
  error,
  onSubmit,
  onCancel,
}: {
  /** The trade being edited; none when adding. */
  trade?: Trade;
  symbols: string[];
  pending: boolean;
  error: unknown;
  onSubmit: (input: TradeInput) => void;
  onCancel: () => void;
}) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const [side, setSide] = useState<'buy' | 'sell'>(trade?.side ?? 'buy');
  const [f, setF] = useState({
    symbol: trade?.symbol ?? '',
    date: trade?.date ?? today(),
    price: text(trade?.price),
    quantity: text(trade?.quantity),
    // null: still following the default rates
    fee: trade ? text(trade.fee) : (null as string | null),
    tax: trade ? text(trade.tax) : (null as string | null),
    takeProfit: text(trade?.takeProfit),
    stopLoss: text(trade?.stopLoss),
    emotion: trade?.emotion ?? '',
    tags: trade?.tags.join(', ') ?? '',
    reason: trade?.reason ?? '',
    review: trade?.review ?? '',
  });
  const [invalid, setInvalid] = useState(false);
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) =>
    setF((s) => ({ ...s, [k]: e.target.value }));

  const price = parseWhole(f.price);
  const quantity = parseWhole(f.quantity);
  const charges = defaultCharges(side, price ?? 0, quantity ?? 0);
  const fee = f.fee ?? String(charges.fee);
  const tax = f.tax ?? String(charges.tax);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const optional = (v: string) => (v.trim() === '' ? null : parseWhole(v));
    const feeValue = parseWhole(fee || '0');
    const taxValue = parseWhole(tax || '0');
    const stop = optional(f.stopLoss);
    const take = optional(f.takeProfit);
    const badPlan = (f.stopLoss.trim() !== '' && stop === null) || (f.takeProfit.trim() !== '' && take === null);
    if (
      !f.symbol.trim() ||
      price === null ||
      (price > 0 && price < 100) ||
      !quantity ||
      feeValue === null ||
      taxValue === null ||
      badPlan
    ) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    onSubmit({
      symbol: f.symbol.trim().toUpperCase(),
      side,
      date: f.date,
      price,
      quantity,
      fee: feeValue,
      tax: taxValue,
      stopLoss: stop,
      takeProfit: take,
      emotion: f.emotion,
      tags: f.tags.split(',').map((s) => s.trim()).filter(Boolean),
      reason: f.reason,
      review: f.review,
    });
  };

  const input = (k: keyof typeof f, value: string, placeholder?: string) => (
    <Input id={`j-${k}`} inputMode="numeric" value={value} onChange={set(k)} placeholder={placeholder} className="num mt-1.5" />
  );

  return (
    <Panel title={trade ? t('form.editTitle') : t('form.addTitle')}>
      <form onSubmit={submit} className="mt-4 space-y-4" noValidate>
        <Segmented<'buy' | 'sell'>
          label={t('side.label')}
          value={side}
          onChange={setSide}
          options={[
            { value: 'buy', label: t('side.buy') },
            { value: 'sell', label: t('side.sell') },
          ]}
        />
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Field id="j-symbol" label={t('form.symbol')}>
            <Input id="j-symbol" value={f.symbol} onChange={set('symbol')} list="j-symbols" maxLength={12} autoComplete="off" className="mt-1.5 uppercase" />
            <datalist id="j-symbols">
              {symbols.map((s) => (
                <option key={s} value={s} />
              ))}
            </datalist>
          </Field>
          <Field id="j-date" label={t('form.date')}>
            <Input id="j-date" type="date" value={f.date} max={today()} onChange={set('date')} className="mt-1.5" />
          </Field>
          <Field id="j-price" label={t('form.price')} hint={price !== null ? `${formatNumber(locale, price)} ₫` : t('form.priceHint')}>
            {input('price', f.price, '47600')}
          </Field>
          <Field id="j-quantity" label={t('form.quantity')} hint={price && quantity ? `${t('form.value')}: ${formatNumber(locale, price * quantity)} ₫` : undefined}>
            {input('quantity', f.quantity, '100')}
          </Field>
          <Field id="j-fee" label={t('form.fee')}>
            {input('fee', fee)}
          </Field>
          <Field id="j-tax" label={t('form.tax')}>
            {input('tax', tax)}
          </Field>
          <Field id="j-stopLoss" label={t('form.stopLoss')}>
            {input('stopLoss', f.stopLoss)}
          </Field>
          <Field id="j-takeProfit" label={t('form.takeProfit')}>
            {input('takeProfit', f.takeProfit)}
          </Field>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field id="j-tags" label={t('form.tags')}>
            <Input id="j-tags" value={f.tags} onChange={set('tags')} placeholder={t('form.tagsPlaceholder')} className="mt-1.5" />
          </Field>
          <Field id="j-emotion" label={t('form.emotion')}>
            <Select id="j-emotion" value={f.emotion} onChange={set('emotion')} wrapperClassName="mt-1.5">
              <option value="">{t('emotion.none')}</option>
              {EMOTIONS.map((e) => (
                <option key={e} value={e}>
                  {t(`emotion.${e}`)}
                </option>
              ))}
            </Select>
          </Field>
          <Field id="j-reason" label={t('form.reason')}>
            <textarea id="j-reason" rows={3} maxLength={2000} value={f.reason} onChange={set('reason')} className={area} />
          </Field>
          <Field id="j-review" label={t('form.review')}>
            <textarea id="j-review" rows={3} maxLength={2000} value={f.review} onChange={set('review')} className={area} />
          </Field>
        </div>
        {(invalid || Boolean(error)) && (
          <p role="alert" className="text-sm text-danger">
            {invalid ? t('errors.validation_error') : t(`errors.${errorKey(error)}`)}
          </p>
        )}
        <div className="flex gap-2">
          <Button type="submit" disabled={pending}>
            {t('form.save')}
          </Button>
          <Button variant="ghost" onClick={onCancel}>
            {t('form.cancel')}
          </Button>
        </div>
      </form>
    </Panel>
  );
}
