'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { useStock, useStreamingSymbols } from '@/features/stocks';
import { Button, Input, Label, Panel, Segmented, Term } from '@/shared/components/ui';
import { formatDateTime, formatNumber } from '@/shared/utils/format';
import { usePaperActions } from '../hooks/use-paper';
import { errorKey } from '../lib/errors';
import { estimate, maxBuy } from '../lib/estimate';
import type { Account } from '../types';

const SYMBOL_RE = /^[A-Z0-9]{1,12}$/;

/** Latest price of the chosen symbol, in VND. Mounted per symbol, so it also asks for it to be tracked. */
function usePrice(symbol: string) {
  const stock = useStock(symbol);
  const last = stock.data?.price?.last;
  return { price: last ? Math.round(last * 1000) : null, time: stock.data?.price?.time };
}

function Ticket({ account, symbol, side }: { account: Account; symbol: string; side: 'buy' | 'sell' }) {
  const t = useTranslations('paper');
  const locale = useLocale();
  const actions = usePaperActions();
  const { price, time } = usePrice(symbol);
  const [input, setInput] = useState(String(account.rules.lot));
  const quantity = /^\d{1,8}$/.test(input) ? Number(input) : 0;
  const lots = quantity > 0 && quantity % account.rules.lot === 0;
  const sellable = account.holdings.find((h) => h.symbol === symbol)?.sellable ?? 0;
  const most = side === 'buy' ? (price ? maxBuy(account.rules, account.cash, price) : 0) : sellable;
  const money = (v: number) => `${formatNumber(locale, v)} ₫`;
  const cost = price && lots ? estimate(account.rules, side, price, quantity) : null;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (lots && quantity <= most) actions.order.mutate({ symbol, side, quantity });
  };

  return (
    <form onSubmit={submit} className="space-y-3">
      <dl className="num grid grid-cols-2 gap-3 text-sm">
        <div>
          <dt className="text-xs text-text-muted">{t('order.price')}</dt>
          <dd className="font-semibold">{price ? money(price) : '—'}</dd>
          {time && <dd className="text-xs text-text-muted">{formatDateTime(locale, time)}</dd>}
        </div>
        <div>
          <dt className="text-xs text-text-muted">
            {side === 'buy' ? t('order.maxBuy') : <Term id="sellable">{t('order.sellable')}</Term>}
          </dt>
          <dd className="font-semibold">{formatNumber(locale, most)}</dd>
        </div>
        <div>
          <dt className="text-xs text-text-muted">{t('order.fees')}</dt>
          <dd className="font-semibold">{cost ? money(cost.fee + cost.tax) : '—'}</dd>
        </div>
        <div>
          <dt className="text-xs text-text-muted">{t(side === 'buy' ? 'order.pay' : 'order.receive')}</dt>
          <dd className="font-semibold">{cost ? money(cost.total) : '—'}</dd>
        </div>
      </dl>
      <div className="flex flex-wrap items-end gap-3">
        <div className="w-40">
          <Label htmlFor="p-quantity">{t('order.quantity')}</Label>
          <Input
            id="p-quantity"
            inputMode="numeric"
            value={input}
            onChange={(e) => setInput(e.target.value.trim())}
            invalid={input !== '' && !lots}
            className="num mt-1.5"
          />
        </div>
        <Button
          type="submit"
          disabled={!account.market.open || !lots || !price || quantity > most || actions.order.isPending}
        >
          {t(side === 'buy' ? 'order.buy' : 'order.sell', { symbol })}
        </Button>
      </div>
      {!lots && input !== '' && (
        <p className="text-xs text-danger">{t('order.lot', { lot: account.rules.lot })}</p>
      )}
      {actions.order.error && (
        <p role="alert" className="text-sm text-danger">
          {t(`errors.${errorKey(actions.order.error)}`)}
        </p>
      )}
      {actions.order.data && (
        <p role="status" className="num text-sm">
          {t('order.filled', {
            side: t(`side.${actions.order.data.side}`),
            quantity: formatNumber(locale, actions.order.data.quantity),
            symbol: actions.order.data.symbol,
            price: formatNumber(locale, actions.order.data.price),
          })}
        </p>
      )}
    </form>
  );
}

export function OrderForm({ account, className }: { account: Account; className?: string }) {
  const t = useTranslations('paper');
  const tracked = useStreamingSymbols();
  const [side, setSide] = useState<'buy' | 'sell'>('buy');
  const [input, setInput] = useState('');
  const [symbol, setSymbol] = useState('');
  const choose = (value: string) => {
    const s = value.trim().toUpperCase();
    setInput(value.toUpperCase());
    setSymbol(SYMBOL_RE.test(s) && s.length >= 3 ? s : '');
  };

  return (
    <Panel title={t('order.title')} className={className}>
      <div className="mt-4 space-y-4">
        <Segmented<'buy' | 'sell'>
          label={t('order.title')}
          value={side}
          onChange={setSide}
          options={[
            { value: 'buy', label: t('side.buy') },
            { value: 'sell', label: t('side.sell') },
          ]}
        />
        <div className="w-44">
          <Label htmlFor="p-symbol">{t('order.symbol')}</Label>
          <Input
            id="p-symbol"
            value={input}
            onChange={(e) => choose(e.target.value)}
            list="p-symbols"
            autoComplete="off"
            placeholder="FPT"
            maxLength={12}
            className="mt-1.5 uppercase"
          />
          <datalist id="p-symbols">
            {[...new Set([...account.holdings.map((h) => h.symbol), ...(tracked.data ?? [])])].map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        </div>
        {symbol && <Ticket key={`${symbol}-${side}`} account={account} symbol={symbol} side={side} />}
      </div>
    </Panel>
  );
}
