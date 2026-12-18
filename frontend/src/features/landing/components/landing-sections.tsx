'use client';

import {
  ArrowRight,
  BarChart3,
  CandlestickChart,
  ChevronDown,
  CircleCheck,
  NotebookPen,
  ScanSearch,
  type LucideIcon,
} from 'lucide-react';
import { useTranslations } from 'next-intl';
import { type ComponentType, useState } from 'react';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';
import { collapseFaq, expandFaq } from '../hooks/use-landing-motion';
import { AnalysisArt, CandleArt, JournalArt, PriceBoardArt } from './landing-art';
import { linkButton, Section, SectionHeading } from './section';

const STRIP = [
  { key: 'realOrders', value: 0 },
  { key: 'exchanges', value: 3 },
  { key: 'languages', value: 2 },
] as const;

/** A slim spec bar under the market window: each fact reads left to right (number, then label and detail). */
export function CommitmentStrip() {
  const t = useTranslations('landing.strip');
  return (
    <Section className="border-b border-hairline bg-bg">
      <dl className="mx-auto grid max-w-[1200px] grid-cols-1 divide-y divide-hairline sm:grid-cols-3 sm:divide-x sm:divide-y-0">
        {STRIP.map((item) => (
          <div key={item.key} className="grid grid-cols-[auto_1fr] items-baseline gap-x-4 px-4 py-5 sm:px-6 lg:px-8">
            <dt className="col-start-2 row-start-1 font-mono text-[11px] font-medium tracking-[0.05em] text-text-muted uppercase">
              {t(`${item.key}.label`)}
            </dt>
            <dd className="num col-start-1 row-span-2 row-start-1 self-center text-[30px] leading-none font-semibold tracking-tight text-text">
              {item.value}
            </dd>
            <dd className="col-start-2 row-start-2 mt-1 text-[13px] leading-5 text-text-muted">
              {t(`${item.key}.detail`)}
            </dd>
          </div>
        ))}
      </dl>
    </Section>
  );
}

/** Large left-aligned editorial statement introducing the unified workspace. */
export function ShowcaseStatement() {
  const t = useTranslations('landing.showcase');
  return (
    <Section className="border-b border-hairline bg-bg py-16 sm:py-24">
      <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
        <p className="font-mono text-xs font-medium tracking-[0.06em] text-text-muted uppercase">
          {t('eyebrow')}
        </p>
        <h2 className="mt-3 max-w-3xl text-[28px] leading-[1.16] font-medium tracking-[-0.03em] text-balance text-text sm:text-[42px]">
          {t('title')}
        </h2>
        <p className="mt-4 max-w-2xl text-base leading-7 text-pretty text-text-muted sm:text-[17px]">
          {t('lead')}
        </p>
      </div>
    </Section>
  );
}

const FEATURES: Array<{
  key: 'board' | 'chart' | 'analysis' | 'journal';
  icon: LucideIcon;
  Art: ComponentType;
}> = [
  { key: 'board', icon: BarChart3, Art: PriceBoardArt },
  { key: 'chart', icon: CandlestickChart, Art: CandleArt },
  { key: 'analysis', icon: ScanSearch, Art: AnalysisArt },
  { key: 'journal', icon: NotebookPen, Art: JournalArt },
];

/** Full-width stacked rows: left side has mono index, icon tile, title and text; right side a gridded illustration panel. */
export function Features() {
  const t = useTranslations('landing.features');
  const total = String(FEATURES.length).padStart(2, '0');

  return (
    <Section id="features" className="bg-bg py-16 sm:py-24">
      <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
        <SectionHeading
          eyebrow={t('eyebrow')}
          title={t('title')}
          lead={t('lead')}
          action={<p className="font-mono text-[11.5px] text-text-muted">{t('illustrative')}</p>}
        />

        <ul className="mt-10 flex flex-col gap-5">
          {FEATURES.map(({ key, icon: Icon, Art }, index) => (
            <li
              key={key}
              className="grid overflow-hidden rounded-xl border border-hairline bg-surface lg:grid-cols-12"
            >
              <div className="flex flex-col justify-between border-b border-hairline p-6 sm:p-8 lg:col-span-5 lg:border-r lg:border-b-0">
                <p className="font-mono text-xs text-text-muted">
                  {String(index + 1).padStart(2, '0')} / {total}
                </p>

                <div className="mt-8">
                  <span className="grid size-10 place-items-center rounded-lg border border-hairline bg-surface-2 text-text">
                    <Icon aria-hidden className="size-4" />
                  </span>
                  <h3 className="mt-4 text-xl font-semibold tracking-[-0.02em] text-text sm:text-2xl">
                    {t(`items.${key}.title`)}
                  </h3>
                  <p className="mt-2.5 text-sm leading-6 text-text-muted">{t(`items.${key}.text`)}</p>
                </div>
              </div>

              <div className="landing-grid-panel flex min-h-[260px] items-center justify-center bg-surface-2/60 p-6 sm:p-8 lg:col-span-7">
                <Art />
              </div>
            </li>
          ))}
        </ul>
      </div>
    </Section>
  );
}

const STEPS = ['follow', 'analyse', 'practise'] as const;

/** Three steps as accessible tabs on a #fafafa band with white bordered cards. */
export function HowItWorks() {
  const t = useTranslations('landing.how');
  const [active, setActive] = useState(0);
  const step = STEPS[active];

  return (
    <Section id="how" className="border-t border-hairline bg-surface-2 py-16 sm:py-24">
      <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
        <SectionHeading eyebrow={t('eyebrow')} title={t('title')} />

        <div
          role="tablist"
          aria-label={t('tabsLabel')}
          className="mt-10 grid gap-3 sm:grid-cols-3"
        >
          {STEPS.map((k, index) => {
            const selected = index === active;
            return (
              <button
                key={k}
                id={`tab-${k}`}
                type="button"
                role="tab"
                aria-selected={selected}
                aria-controls={`panel-${k}`}
                onClick={() => setActive(index)}
                className={cn(
                  'flex flex-col items-start rounded-xl border bg-surface p-5 text-left transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus',
                  selected ? 'border-text' : 'border-hairline hover:border-text-muted/50',
                )}
              >
                <span className="flex w-full items-center justify-between font-mono text-xs text-text-muted">
                  <span>{String(index + 1).padStart(2, '0')}</span>
                  {selected && <span aria-hidden className="size-1.5 rounded-full bg-accent" />}
                </span>
                <span className="mt-3 text-base font-semibold tracking-[-0.01em] text-text">
                  {t(`steps.${k}.label`)}
                </span>
                <span className="mt-1 text-[13px] leading-5 text-text-muted">
                  {t(`steps.${k}.title`)}
                </span>
              </button>
            );
          })}
        </div>

        <div
          id={`panel-${step}`}
          role="tabpanel"
          aria-labelledby={`tab-${step}`}
          className="mt-4 rounded-xl border border-hairline bg-surface p-6 sm:p-8"
        >
          <div className="grid gap-8 lg:grid-cols-12 lg:items-start">
            <div className="lg:col-span-6">
              <p className="font-mono text-xs text-text-muted">
                {t('stepNumber', { n: active + 1 })}
              </p>
              <h3 className="mt-2 text-2xl font-semibold tracking-[-0.02em] text-text">
                {t(`steps.${step}.title`)}
              </h3>
              <p className="mt-3 text-[15px] leading-6 text-text-muted">{t(`steps.${step}.text`)}</p>
            </div>
            <ul className="grid gap-3 border-t border-hairline pt-6 lg:col-span-6 lg:border-t-0 lg:border-l lg:pt-0 lg:pl-8">
              {(['p1', 'p2', 'p3'] as const).map((p) => (
                <li key={p} className="flex items-start gap-2.5 text-sm leading-6 text-text">
                  <CircleCheck aria-hidden className="mt-1 size-4 shrink-0 text-text-muted" />
                  <span>{t(`steps.${step}.${p}`)}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </div>
    </Section>
  );
}

const FAQ_KEYS = ['orders', 'data', 'ai', 'privacy'] as const;

/** Centered narrow FAQ list with hairline rows and native <details> motion. */
export function Faq() {
  const t = useTranslations('landing.faq');
  return (
    <Section id="faq" className="border-t border-hairline bg-bg py-16 sm:py-24">
      <div className="mx-auto max-w-3xl px-4 sm:px-6">
        <div className="text-center">
          <p className="font-mono text-xs font-medium tracking-[0.06em] text-text-muted uppercase">
            {t('eyebrow')}
          </p>
          <h2 className="mt-2 text-[28px] leading-[1.15] font-semibold tracking-[-0.03em] text-balance text-text sm:text-[36px]">
            {t('title')}
          </h2>
          <p className="mt-3 text-[15px] leading-6 text-text-muted">{t('lead')}</p>
        </div>

        <div className="mt-10 divide-y divide-hairline border-y border-hairline">
          {FAQ_KEYS.map((key) => (
            <details
              key={key}
              className="group"
              onToggle={(event) => {
                if (event.currentTarget.open) expandFaq(event.currentTarget);
              }}
            >
              <summary
                onClick={(event) => {
                  const details = event.currentTarget.parentElement as HTMLDetailsElement;
                  if (details.open && collapseFaq(details)) {
                    event.preventDefault();
                  }
                }}
                className="flex cursor-pointer list-none items-center justify-between gap-6 py-5 text-[15px] font-medium text-text transition-colors hover:text-text-muted focus-visible:outline-2 focus-visible:outline-focus sm:text-base [&::-webkit-details-marker]:hidden"
              >
                <span>{t(`items.${key}.q`)}</span>
                <ChevronDown
                  aria-hidden
                  className="size-4 shrink-0 text-text-muted transition-transform duration-200 group-open:rotate-180"
                />
              </summary>
              <div data-faq-body className="overflow-hidden">
                <p className="pb-5 text-sm leading-6 text-text-muted">{t(`items.${key}.a`)}</p>
              </div>
            </details>
          ))}
        </div>
      </div>
    </Section>
  );
}

/** Plain centered closing block: large heading, short text, and two actions. */
export function FinalCta() {
  const t = useTranslations('landing');
  const { isAuthenticated } = useSession();
  return (
    <Section className="border-t border-hairline bg-bg px-4 py-20 text-center sm:px-6 sm:py-28">
      <div className="mx-auto max-w-2xl">
        <h2 className="text-[32px] leading-[1.12] font-semibold tracking-[-0.035em] text-balance text-text sm:text-[48px]">
          {t('finalCta.title')}
        </h2>
        <p className="mx-auto mt-4 max-w-xl text-[15px] leading-6 text-text-muted sm:text-base">
          {t('finalCta.text')}
        </p>
        <div className="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
          <Link href="/dashboard" className={cn(linkButton.base, linkButton.md, linkButton.primary)}>
            {isAuthenticated ? t('cta.openApp') : t('cta.viewMarket')}{' '}
            <ArrowRight aria-hidden className="size-4" />
          </Link>
          {!isAuthenticated && (
            <Link href="/login" className={cn(linkButton.base, linkButton.md, linkButton.secondary)}>
              {t('cta.signIn')}
            </Link>
          )}
        </div>
      </div>
    </Section>
  );
}

export function LandingFooter() {
  const t = useTranslations('landing');
  const tc = useTranslations('common');
  const { isAuthenticated } = useSession();
  return (
    <footer className="border-t border-hairline bg-bg py-12 sm:py-16">
      <div className="mx-auto max-w-[1200px] px-4 text-[13px] text-text-muted sm:px-6 lg:px-8">
        <div className="grid gap-10 lg:grid-cols-[1fr_auto]">
          <div className="max-w-md space-y-3">
            <p className="inline-flex items-center gap-2 font-semibold tracking-[-0.02em] text-text">
              <span className="grid size-6 place-items-center rounded-md bg-primary text-primary-text">
                <CandlestickChart aria-hidden className="size-3.5" />
              </span>
              {tc('appName')}
            </p>
            <p className="leading-5">{t('footer.disclaimer')}</p>
          </div>

          <nav aria-label={t('footer.linksLabel')} className="flex flex-wrap gap-x-10 gap-y-6">
            <div className="flex flex-col gap-2.5">
              <a href="#features" className="transition-colors hover:text-text">
                {t('nav.features')}
              </a>
              <a href="#how" className="transition-colors hover:text-text">
                {t('nav.how')}
              </a>
              <a href="#faq" className="transition-colors hover:text-text">
                {t('nav.faq')}
              </a>
            </div>
            <div className="flex flex-col gap-2.5">
              <Link href="/dashboard" className="transition-colors hover:text-text">
                {isAuthenticated ? t('cta.openApp') : t('cta.viewMarket')}
              </Link>
              {!isAuthenticated && (
                <Link href="/login" className="transition-colors hover:text-text">
                  {t('cta.signIn')}
                </Link>
              )}
            </div>
          </nav>
        </div>

        <div className="mt-10 flex flex-wrap items-center justify-between gap-4 border-t border-hairline pt-6 font-mono text-[11.5px]">
          <p>{t('footer.source')}</p>
          <p>{t('hero.eyebrow')}</p>
        </div>
      </div>
    </footer>
  );
}
