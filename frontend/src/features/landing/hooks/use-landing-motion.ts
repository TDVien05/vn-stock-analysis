'use client';

import { useGSAP } from '@gsap/react';
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { type RefObject } from 'react';
import { prefersReducedMotion } from '@/shared/components/motion/reduced-motion';

gsap.registerPlugin(useGSAP, ScrollTrigger);

/**
 * Calm, scroll-linked motion for the landing page (DESIGN.md A5 / B11).
 * Markers in the markup:
 * - `data-hero-in`: hero elements fade and rise gently on load.
 * - `data-reveal`: sections fade and rise once when scrolled into view.
 * Under reduced motion nothing animates. No loops; nothing runs while idle.
 */
export function useLandingMotion(scope: RefObject<HTMLElement | null>) {
  useGSAP(
    () => {
      if (prefersReducedMotion()) return;

      const heroItems = gsap.utils.toArray<HTMLElement>('[data-hero-in]');
      if (heroItems.length) {
        gsap.from(heroItems, {
          opacity: 0,
          y: 14,
          duration: 0.55,
          ease: 'expo.out',
          stagger: 0.06,
          clearProps: 'opacity,transform',
        });
      }

      gsap.utils.toArray<HTMLElement>('[data-reveal]').forEach((section) => {
        gsap.from(section, {
          opacity: 0,
          y: 20,
          duration: 0.6,
          ease: 'expo.out',
          clearProps: 'opacity,transform',
          scrollTrigger: { trigger: section, start: 'top 88%', once: true },
        });
      });
    },
    { scope },
  );
}

/** Opens an FAQ answer by growing its height. Called after the native <details> has opened. */
export function expandFaq(details: HTMLDetailsElement) {
  const body = details.querySelector<HTMLElement>('[data-faq-body]');
  if (!body || prefersReducedMotion()) return;
  gsap.fromTo(
    body,
    { height: 0, opacity: 0 },
    { height: 'auto', opacity: 1, duration: 0.4, ease: 'expo.out', clearProps: 'height,opacity' },
  );
}

/** Closes an FAQ answer smoothly, then closes the <details>. Returns false when it did not animate. */
export function collapseFaq(details: HTMLDetailsElement): boolean {
  const body = details.querySelector<HTMLElement>('[data-faq-body]');
  if (!body || prefersReducedMotion()) return false;
  gsap.to(body, {
    height: 0,
    opacity: 0,
    duration: 0.3,
    ease: 'power3.in',
    onComplete: () => {
      details.open = false;
      gsap.set(body, { clearProps: 'height,opacity' });
    },
  });
  return true;
}
