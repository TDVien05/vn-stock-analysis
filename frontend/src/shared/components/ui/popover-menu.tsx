'use client';

import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';

/**
 * Click-to-open menu anchored to its trigger. Closes on outside click, Escape (focus returns to the
 * trigger) and after an item is chosen. No animation (DESIGN.md: menus may animate later via GSAP `pop`).
 */
export function PopoverMenu({
  trigger,
  label,
  children,
  side = 'top',
  className,
  menuClassName = 'inset-x-0',
}: {
  trigger: (props: { open: boolean }) => ReactNode;
  label: string;
  children: (close: () => void) => ReactNode;
  side?: 'top' | 'bottom';
  className?: string;
  /** Width/alignment of the menu; defaults to the trigger's width. */
  menuClassName?: string;
}) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();

  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false);
        buttonRef.current?.focus();
      }
    };
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} className={cn('relative', className)}>
      <button
        ref={buttonRef}
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        aria-label={label}
        onClick={() => setOpen((v) => !v)}
        className="w-full rounded-lg text-left focus-visible:outline-2 focus-visible:outline-focus"
      >
        {trigger({ open })}
      </button>
      {open && (
        <div
          id={menuId}
          role="menu"
          aria-label={label}
          className={cn(
            'absolute z-20 rounded-xl border border-hairline bg-raised p-1.5 shadow-soft',
            side === 'top' ? 'bottom-full mb-2' : 'top-full mt-2',
            menuClassName,
          )}
        >
          {children(() => setOpen(false))}
        </div>
      )}
    </div>
  );
}

export function MenuItem({
  icon,
  children,
  onSelect,
  checked,
  disabled,
}: {
  icon?: ReactNode;
  children: ReactNode;
  onSelect: () => void;
  checked?: boolean;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      role={checked === undefined ? 'menuitem' : 'menuitemradio'}
      aria-checked={checked}
      disabled={disabled}
      onClick={onSelect}
      className="flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 text-sm text-text hover:bg-fill focus-visible:bg-fill focus-visible:outline-none disabled:opacity-50"
    >
      {icon}
      <span className="flex-1 text-left">{children}</span>
    </button>
  );
}

export function MenuSeparator() {
  return <div role="separator" className="my-1.5 h-px bg-hairline" />;
}

export function MenuLabel({ children }: { children: ReactNode }) {
  return <p className="px-2.5 pb-1 pt-1.5 text-xs text-text-muted">{children}</p>;
}
