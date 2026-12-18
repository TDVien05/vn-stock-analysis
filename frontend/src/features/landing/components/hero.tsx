'use client';

import { ArrowRight, ShieldCheck } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useSession } from '@/features/auth';
import { Link } from '@/i18n/navigation';
import { cn } from '@/shared/utils/cn';
import { MarketPanel } from './market-panel';
import { linkButton } from './section';

/** Centered light hero over a fading square grid, followed by a dotted band framing the live VN-Index window. */
export function Hero() {
  const t = useTranslations('landing.hero');
  const tc = useTranslations('landing.cta');
  const tm = useTranslations('landing.market');
  const { isAuthenticated } = useSession();

  return (
    <>
      <section data-hero className="relative overflow-hidden bg-bg text-text">
        <div aria-hidden className="landing-grid pointer-events-none absolute inset-0" />

        <div className="relative mx-auto flex max-w-[1200px] flex-col items-center px-4 pt-16 pb-16 text-center sm:px-6 sm:pt-24 sm:pb-20 lg:px-8">
          <p
            data-hero-in
            className="inline-flex items-center gap-2 font-mono text-xs font-medium tracking-[0.04em] text-text-muted uppercase"
          >
            <span aria-hidden className="size-1.5 rounded-full bg-accent" />
            {t('eyebrow')}
          </p>

          <h1
            data-hero-in
            className="mt-5 max-w-4xl text-[36px] leading-[1.14] font-semibold tracking-[-0.035em] text-balance sm:text-[54px] sm:leading-[1.1] lg:text-[64px]"
          >
            <span className="block">{t('titleLine1')}</span>
            <span className="block">{t('titleLine2')}</span>
          </h1>

          <p
            data-hero-in
            className="mt-5 max-w-xl text-base leading-7 text-pretty text-text-muted sm:text-[18px]"
          >
            {t('subtitle')}
          </p>

          <div data-hero-in className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
            {isAuthenticated ? (
              <Link href="/dashboard" className={cn(linkButton.base, linkButton.md, linkButton.primary)}>
                {tc('openApp')} <ArrowRight aria-hidden className="size-4" />
              </Link>
            ) : (
              <>
                <Link href="/dashboard" className={cn(linkButton.base, linkButton.md, linkButton.primary)}>
                  {tc('viewMarket')} <ArrowRight aria-hidden className="size-4" />
                </Link>
                <Link href="/login" className={cn(linkButton.base, linkButton.md, linkButton.secondary)}>
                  {tc('signIn')}
                </Link>
              </>
            )}
          </div>

          <p data-hero-in className="mt-7 flex items-start justify-center gap-2 text-[13px] text-text-muted">
            <ShieldCheck aria-hidden className="mt-0.5 size-4 shrink-0" />
            <span>{t('note')}</span>
          </p>
        </div>
      </section>

      <section className="landing-dots border-y border-hairline bg-surface-2 py-10 sm:py-14">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="overflow-hidden rounded-xl border border-hairline bg-surface shadow-soft">
            <div className="flex items-center justify-between gap-4 border-b border-hairline bg-surface-2 px-4 py-2.5">
              <div className="flex items-center gap-2.5 text-xs font-medium text-text">
                <span aria-hidden className="size-2 rounded-full bg-accent" />
                <span>{tm('windowTitle')}</span>
              </div>
              <span className="font-mono text-[11px] text-text-muted">HOSE · VNINDEX</span>
            </div>
            <MarketPanel />
          </div>
        </div>
      </section>
    </>
  );
}
