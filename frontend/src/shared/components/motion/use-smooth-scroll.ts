'use client';

import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis, { type LenisOptions } from 'lenis';
import 'lenis/dist/lenis.css';
import { useEffect } from 'react';
import { prefersReducedMotion } from './reduced-motion';

gsap.registerPlugin(ScrollTrigger);

/**
 * Smooth window scrolling with Lenis, driven by GSAP's ticker so scroll-linked animations share one frame loop.
 * The only place that creates Lenis (DESIGN.md A5, B6): call it from the landing page only, never from pages
 * with sticky headers, long tables or virtualised lists. Does nothing under reduced motion.
 * Keep `options` stable (a module constant).
 */
export function useSmoothScroll(options?: Partial<LenisOptions>) {
  useEffect(() => {
    if (prefersReducedMotion()) return;

    const lenis = new Lenis({ allowNestedScroll: true, autoRaf: false, ...options });
    const tick = (time: number) => lenis.raf(time * 1000);
    gsap.ticker.add(tick);
    gsap.ticker.lagSmoothing(0);
    const stopSync = lenis.on('scroll', ScrollTrigger.update);

    return () => {
      stopSync();
      gsap.ticker.remove(tick);
      gsap.ticker.lagSmoothing(500, 33);
      lenis.destroy();
    };
  }, [options]);
}
