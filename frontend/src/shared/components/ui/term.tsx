'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { cn } from '@/shared/utils/cn';
import type messages from '@/i18n/messages/vi.json';

export type GlossaryId = keyof (typeof messages)['glossary'];

const OPEN_DELAY = 120;
const CLOSE_DELAY = 120;
const GAP = 10;
const EDGE = 8;

type Place = { top: number; left: number; arrow: number; above: boolean };

/**
 * A financial term with its definition on demand (DESIGN.md B12). Opens on hover, keyboard focus and
 * tap; closes on leave, blur, Escape or a tap elsewhere. The card is portalled to <body> with fixed
 * positioning so scrolling tables do not clip it. Do not nest inside a button or link.
 */
export function Term({
  id,
  children,
  className,
}: {
  id: GlossaryId;
  children: ReactNode;
  className?: string;
}) {
  const t = useTranslations('glossary');
  const tipId = useId();
  const [open, setOpen] = useState(false);
  const [place, setPlace] = useState<Place | null>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const card = useRef<HTMLDivElement>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  const show = (v: boolean, delay = 0) => {
    clearTimeout(timer.current);
    const apply = () => {
      setOpen(v);
      if (!v) setPlace(null);
    };
    if (delay) timer.current = setTimeout(apply, delay);
    else apply();
  };

  useEffect(() => () => clearTimeout(timer.current), []);

  useLayoutEffect(() => {
    if (!open) return;
    const move = () => {
      const a = trigger.current?.getBoundingClientRect();
      const c = card.current;
      if (!a || !c) return;
      // offsetWidth/Height ignore the entry animation's scale.
      const w = c.offsetWidth;
      const h = c.offsetHeight;
      const vw = document.documentElement.clientWidth;
      const center = a.left + a.width / 2;
      const left = Math.max(EDGE, Math.min(center - w / 2, vw - w - EDGE));
      const above = a.top - h - GAP >= EDGE || a.bottom + h + GAP > window.innerHeight;
      setPlace({
        left,
        top: above ? a.top - h - GAP : a.bottom + GAP,
        arrow: Math.max(14, Math.min(center - left, w - 14)),
        above,
      });
    };
    move();
    window.addEventListener('scroll', move, true);
    window.addEventListener('resize', move);
    return () => {
      window.removeEventListener('scroll', move, true);
      window.removeEventListener('resize', move);
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const close = () => {
      clearTimeout(timer.current);
      setOpen(false);
      setPlace(null);
    };
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && close();
    const onDown = (e: PointerEvent) => {
      const node = e.target as Node;
      if (!trigger.current?.contains(node) && !card.current?.contains(node)) close();
    };
    document.addEventListener('keydown', onKey);
    document.addEventListener('pointerdown', onDown);
    return () => {
      document.removeEventListener('keydown', onKey);
      document.removeEventListener('pointerdown', onDown);
    };
  }, [open]);

  const formula = t.has(`${id}.formula`) ? t(`${id}.formula` as 'roe.formula') : null;

  return (
    <>
      <button
        ref={trigger}
        type="button"
        aria-describedby={open ? tipId : undefined}
        onPointerEnter={(e) => e.pointerType !== 'touch' && show(true, OPEN_DELAY)}
        onPointerLeave={(e) => e.pointerType !== 'touch' && show(false, CLOSE_DELAY)}
        onFocus={() => show(true)}
        onBlur={() => show(false)}
        onClick={() => show(true)}
        className={cn(
          'cursor-help text-left rounded-sm underline decoration-text-muted/50 decoration-dotted underline-offset-4 transition-colors hover:text-text hover:decoration-text focus-visible:outline-2 focus-visible:outline-focus',
          className,
        )}
      >
        {children}
      </button>
      {open &&
        createPortal(
          <div
            ref={card}
            id={tipId}
            role="tooltip"
            onPointerEnter={() => show(true)}
            onPointerLeave={(e) => e.pointerType !== 'touch' && show(false, CLOSE_DELAY)}
            // Keep focus on the trigger while the user selects text in the card.
            onMouseDown={(e) => e.preventDefault()}
            className={cn(
              'fixed z-50 w-72 max-w-[calc(100vw-16px)] rounded-xl border border-hairline bg-raised p-3.5 text-left text-xs font-normal normal-case leading-relaxed tracking-normal text-text shadow-[0_12px_32px_rgb(0_0_0/0.28)]',
              place ? (place.above ? 'term-in-up' : 'term-in-down') : 'invisible',
            )}
            style={place ? { top: place.top, left: place.left } : { top: 0, left: 0 }}
          >
            <p className="text-sm font-semibold">{t(`${id}.title`)}</p>
            <p className="mt-1.5 text-text-muted">{t(`${id}.body`)}</p>
            {formula && <p className="num mt-2.5 rounded-lg bg-fill px-2.5 py-1.5 font-medium">{formula}</p>}
            {place && (
              <span
                aria-hidden
                className={cn(
                  'absolute size-2.5 -translate-x-1/2 rotate-45 border-hairline bg-raised',
                  place.above ? '-bottom-[6px] border-b border-r' : '-top-[6px] border-l border-t',
                )}
                style={{ left: place.arrow }}
              />
            )}
          </div>,
          document.body,
        )}
    </>
  );
}
