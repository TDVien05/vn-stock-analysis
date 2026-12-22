'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useRef, useState, type FormEvent } from 'react';
import { useSession } from '@/features/auth';
import { PriceChartPanel, useStreamingSymbols } from '@/features/stocks';
import { Link, useRouter } from '@/i18n/navigation';
import { AiDisclaimer } from '@/shared/components/ai';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, Input, Label, Panel, Segmented, Skeleton, Term, ToggleButton } from '@/shared/components/ui';
import { captureChartPng } from '@/shared/utils/capture-svg';
import { formatDate } from '@/shared/utils/format';
import { useAnalyze, useSnapshot } from '../hooks/use-insight';
import { errorKey } from '../lib/format';
import { readingOutdated } from '../lib/moved';
import { STYLES, type Analysis, type Style, type Technical } from '../types';
import { AskPanel, DroppedNotice } from './ask-panel';
import { CriteriaList } from './criteria-list';
import { DataNotice } from './data-notice';
import { ReadingNumbers } from './reading-numbers';
import { ReadingSections } from './reading-sections';
import { SavedPanel } from './saved-panel';
import { SignalList } from './signal-list';
import { TechnicalTable } from './technical-table';

const SYMBOL_RE = /^[A-Z0-9]{1,12}$/;

/**
 * The analysis tab: pick a symbol and an investing style, see the data, then ask for an AI reading that
 * assesses the data against the style's criteria. It never says whether to buy.
 */
export function InsightView({ initialSymbol }: { initialSymbol?: string }) {
  const t = useTranslations('insight');
  const router = useRouter();
  const start = initialSymbol && SYMBOL_RE.test(initialSymbol) ? initialSymbol : null;
  const [input, setInput] = useState(start ?? '');
  const [symbol, setSymbol] = useState<string | null>(start);
  const tracked = useStreamingSymbols();
  const loadError = useLoadError(tracked);

  const show = (raw: string) => {
    const s = raw.trim().toUpperCase();
    if (!SYMBOL_RE.test(s)) return;
    setInput(s);
    setSymbol(s);
    router.replace(`/analysis?symbol=${s}`);
  };
  const open = (e: FormEvent) => {
    e.preventDefault();
    show(input);
  };
  const quick = tracked.data ?? [];

  return (
    <div className="space-y-4">
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>

      <form onSubmit={open} className="surface flex flex-wrap items-end gap-x-3 gap-y-2 px-4 py-3">
        <div className="w-44">
          <Label htmlFor="insight-symbol">{t('symbol')}</Label>
          <Input
            id="insight-symbol"
            value={input}
            onChange={(e) => setInput(e.target.value.toUpperCase())}
            list="insight-symbols"
            autoComplete="off"
            placeholder="FPT"
            maxLength={12}
            className="mt-1.5 uppercase"
          />
          <datalist id="insight-symbols">
            {quick.map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        </div>
        <Button type="submit" variant="secondary" disabled={!SYMBOL_RE.test(input.trim().toUpperCase())}>
          {t('open')}
        </Button>
        <p className="min-w-0 flex-1 basis-64 pb-2 text-xs text-text-muted">{t('symbolHint')}</p>
      </form>

      {symbol ? (
        <SymbolInsight key={symbol} symbol={symbol} />
      ) : (
        <Panel title={t('picker.title')}>
          {tracked.data && (
            <p className="mt-2 text-xs text-text-muted">{quick.length > 0 ? t('picker.hint') : t('picker.empty')}</p>
          )}
          {loadError ? (
            <LoadError
              className="mt-3"
              onRetry={() => void tracked.refetch()}
              retrying={tracked.isFetching}
            />
          ) : !tracked.data ? (
            <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6">
              {Array.from({ length: 6 }, (_, i) => (
                <Skeleton key={i} className="h-9 w-full" />
              ))}
            </div>
          ) : (
            quick.length > 0 && (
              <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6">
                {quick.map((s) => (
                  <button
                    key={s}
                    type="button"
                    onClick={() => show(s)}
                    className="num rounded-lg border border-hairline bg-surface-2 px-2.5 py-2 text-left text-xs font-semibold text-text transition-colors hover:border-text-muted/50 hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
                  >
                    {s}
                  </button>
                ))}
              </div>
            )
          )}
        </Panel>
      )}
    </div>
  );
}

function SymbolInsight({ symbol }: { symbol: string }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const snap = useSnapshot(symbol);
  const loadError = useLoadError(snap);
  const [style, setStyle] = useState<Style>('long_term'); // shared by the criteria table and the reading
  const { isAuthenticated, user } = useSession();
  const chart = useRef<HTMLDivElement>(null); // the chart on screen, drawn into the picture kept with a reading

  if (snap.data === undefined && !loadError) {
    return (
      <Panel title={symbol}>
        <Skeleton className="mt-4 h-40 w-full" />
      </Panel>
    );
  }
  if (!snap.data) {
    const key = snap.data === null ? 'no_data' : errorKey(loadError);
    return (
      <Panel title={symbol}>
        {key === 'generic' ? (
          <LoadError className="mt-3" onRetry={() => void snap.refetch()} retrying={snap.isFetching} />
        ) : (
          <p role="alert" className="mt-3 text-sm text-text-muted">
            {t(`errors.${key}`)}
          </p>
        )}
        {key === 'no_data' && <TrackHint symbol={symbol} />}
      </Panel>
    );
  }
  const s = snap.data;
  return (
    <div className="space-y-4">
      <div className="grid items-stretch gap-4 xl:grid-cols-12">
        <div className="flex min-w-0 flex-col gap-4 xl:col-span-7">
          <Panel title={t('data', { symbol })}>
            <div className="mt-3 space-y-5">
              <DataNotice status={s.data} lastDate={s.technical.lastDate} />
              <SignalList t={s.technical} />
              <CriteriaList style={style} criteria={s.criteria[style]} />
              <TechnicalTable t={s.technical} />
            </div>
          </Panel>
          {/* Same daily bars and the same indicator formulas as the table and the reading. */}
          <div ref={chart} className="flex min-w-0 flex-1 flex-col">
            <PriceChartPanel
              symbol={symbol}
              initial={{ ma: true, rsi: true, macd: true }}
              className="flex-1"
            />
          </div>
        </div>
        <div className="flex min-w-0 flex-col gap-4 self-start xl:col-span-5">
          {/* Keyed by the user: a reading and answers are private, so they go with the session. */}
          <Reading
            key={`reading-${user?.id ?? 'guest'}`}
            symbol={symbol}
            locale={locale}
            style={style}
            onStyle={setStyle}
            live={s.technical}
            capture={() => captureChartPng(chart.current)}
          />
          <AskPanel key={`ask-${user?.id ?? 'guest'}`} symbol={symbol} />
        </div>
      </div>
      {isAuthenticated && <SavedPanel symbol={symbol} />}
    </div>
  );
}

function TrackHint({ symbol }: { symbol: string }) {
  const t = useTranslations('insight');
  return (
    <p className="mt-2 text-sm">
      <Link href={`/stocks/${symbol}`} className="underline underline-offset-2 hover:text-text">
        {t('trackHint', { symbol })}
      </Link>
    </p>
  );
}

function Reading({
  symbol,
  locale,
  style,
  onStyle,
  live,
  capture,
}: {
  symbol: string;
  locale: string;
  style: Style;
  onStyle: (s: Style) => void;
  /** The live indicators: they keep moving while the reading shown stays as written. */
  live: Technical;
  /** Draws the chart on screen now; null when it cannot. Never rejects. */
  capture: () => Promise<Blob | null>;
}) {
  const t = useTranslations('insight');
  const { isAuthenticated } = useSession();
  const [margin, setMargin] = useState(false);
  const run = useAnalyze(symbol);
  // The last reading stays on screen while the choice changes or a new one is on its way.
  const [shown, setShown] = useState<Analysis | null>(null);
  // Set when a re-run returned the very reading already on screen: nothing was analyzed again.
  const [unchanged, setUnchanged] = useState(false);
  // The reading is kept without its chart picture: capturing or uploading failed.
  const [chartMissing, setChartMissing] = useState(false);

  const analyze = () => {
    setUnchanged(false);
    setChartMissing(false);
    run.mutate(
      {
        style,
        margin,
        picture: capture(), // the chart as it is now, not as it is when the answer arrives
        onChartMissing: () => setChartMissing(true),
      },
      {
        onSuccess: (next) => {
          setUnchanged(shown?.generatedAt === next.generatedAt);
          setShown(next);
        },
      },
    );
  };
  const choiceChanged = () => {
    setUnchanged(false);
    // Resetting mid-request would drop an answer already being paid for.
    if (!run.isPending) run.reset();
  };
  const otherChoice = shown !== null && (shown.style !== style || shown.margin !== margin);
  const date = (iso: string) => formatDate(locale, iso, { dateStyle: 'medium', timeStyle: 'short' });

  return (
    <Panel title={t('reading.title')}>
      <div className="mt-3 space-y-4">
        <div className="space-y-2">
          <Segmented
            label={t('reading.style')}
            value={style}
            onChange={(v) => {
              onStyle(v);
              choiceChanged();
            }}
            options={STYLES.map((s) => ({ value: s, label: t(`styles.${s}.label`) }))}
          />
          <p className="text-xs text-text-muted">{t(`styles.${style}.hint`)}</p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <ToggleButton
            pressed={margin}
            onToggle={() => {
              setMargin((m) => !m);
              choiceChanged();
            }}
          >
            {t('reading.margin')}
          </ToggleButton>
          <span className="text-xs text-text-muted">
            <Term id="margin">{t('reading.marginHelp')}</Term>
          </span>
          {isAuthenticated ? (
            <Button size="sm" disabled={run.isPending} onClick={analyze}>
              {run.isPending ? t('reading.running') : shown ? t('reading.again') : t('reading.run')}
            </Button>
          ) : (
            <span className="text-xs text-text-muted">{t('reading.loginRequired')}</span>
          )}
        </div>
        {run.isPending && <p className="text-xs text-text-muted">{t('reading.wait')}</p>}
        {run.error && (
          <p role="alert" className="text-sm text-danger">
            {t(`errors.${errorKey(run.error)}`)}
          </p>
        )}
        {unchanged && shown && (
          <p role="status" className="text-sm text-text">
            {t('reading.unchanged', { date: date(shown.generatedAt) })}
          </p>
        )}
        {shown && (
          <div className="space-y-3 border-t border-hairline pt-4">
            <p className="text-sm text-text-muted">
              {t(shown.margin ? 'reading.shownForMargin' : 'reading.shownFor', {
                style: t(`styles.${shown.style}.label`),
              })}
              {otherChoice && ` ${t('reading.otherChoice')}`}
            </p>
            <ReadingSections text={shown.text} headings={shown.sections} />
            {shown.technical && readingOutdated(shown.technical, live) && (
              <p
                role="status"
                className="rounded-lg border border-hairline bg-fill px-3 py-2 text-sm text-text"
              >
                {t('reading.outdated')}
              </p>
            )}
            {shown.droppedParts > 0 && <DroppedNotice count={shown.droppedParts} />}
            <p className="text-xs text-text-muted">
              {t('reading.meta', { model: shown.model, date: date(shown.generatedAt) })}
            </p>
            {chartMissing && <p className="text-xs text-text-muted">{t('reading.chartNotSaved')}</p>}
            {shown.technical && (
              <ReadingNumbers technical={shown.technical} generatedAt={shown.generatedAt} />
            )}
          </div>
        )}
        <p className="text-xs text-text-muted">
          {t(shown?.verdict ? 'reading.scopeVerdict' : 'reading.scope')}
        </p>
        <AiDisclaimer />
      </div>
    </Panel>
  );
}
