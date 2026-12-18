'use client';

import { useRef } from 'react';
import { useSmoothScroll } from '@/shared/components/motion/use-smooth-scroll';
import { useLandingMotion } from '../hooks/use-landing-motion';
import { Hero } from './hero';
import { LandingNav } from './landing-nav';
import {
  CommitmentStrip,
  Faq,
  Features,
  FinalCta,
  HowItWorks,
  LandingFooter,
  ShowcaseStatement,
} from './landing-sections';

/** In-page links (#features…) scroll through Lenis and stop below the sticky navigation bar. */
const LENIS_OPTIONS = { anchors: { offset: -64 }, lerp: 0.085 };

/** Public landing page. Always light (.landing); Lenis and scroll-linked motion run here only (DESIGN.md A5). */
export function LandingView() {
  const pageRef = useRef<HTMLDivElement>(null);
  useSmoothScroll(LENIS_OPTIONS);
  useLandingMotion(pageRef);
  return (
    <div ref={pageRef} className="landing min-h-dvh overflow-x-clip bg-bg font-sans text-text">
      <LandingNav />
      <main id="main">
        <Hero />
        <CommitmentStrip />
        <ShowcaseStatement />
        <Features />
        <HowItWorks />
        <Faq />
        <FinalCta />
      </main>
      <LandingFooter />
    </div>
  );
}
