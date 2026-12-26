'use client';

import { useTranslations } from 'next-intl';
import { useRef, useState, type ReactNode } from 'react';
import { Button } from './button';

/**
 * A delete button that asks first, in place: it turns into "delete for good" and "cancel" (DESIGN.md B12).
 * The focus goes to the confirmation, and back to the button on cancel, Escape or a failed delete. After a
 * successful one the caller moves it, because the row is gone.
 */
export function ConfirmDelete({
  onConfirm,
  className,
  disabled,
  children,
  ...label
}: {
  /** Runs the delete; the question stays until the returned promise settles. The caller shows its error. */
  onConfirm: () => unknown;
  /** Classes of an icon button. Without them the button is a small ghost `Button`. */
  className?: string;
  disabled?: boolean;
  children: ReactNode;
  'aria-label'?: string;
  title?: string;
}) {
  const t = useTranslations('common.confirmDelete');
  const [step, setStep] = useState<'idle' | 'asking' | 'busy'>('idle');
  const refocus = useRef(false);

  const close = () => {
    refocus.current = true;
    setStep('idle');
  };
  const cancel = () => {
    if (step === 'asking') close();
  };
  const confirm = async () => {
    if (step !== 'asking') return;
    setStep('busy');
    try {
      await onConfirm();
      setStep('idle'); // no focus here: it would take it from where the caller has just put it
    } catch {
      close(); // the caller shows the error, from its mutation
    }
  };

  if (step !== 'idle') {
    return (
      <span
        className="inline-flex items-center gap-1 whitespace-nowrap rounded-lg bg-surface"
        onKeyDown={(e) => e.key === 'Escape' && cancel()}
      >
        <Button
          autoFocus
          size="sm"
          variant="secondary"
          aria-disabled={step === 'busy'}
          className={step === 'busy' ? 'cursor-not-allowed text-danger! opacity-50' : 'text-danger!'}
          onClick={() => void confirm()}
        >
          {t('confirm')}
        </Button>
        <Button size="sm" variant="ghost" onClick={cancel}>
          {t('cancel')}
        </Button>
      </span>
    );
  }

  const trigger = {
    ...label,
    disabled,
    onClick: () => setStep('asking'),
    children,
  };
  const focusBack = (el: HTMLButtonElement | null) => {
    if (!el || el.disabled || !refocus.current) return;
    refocus.current = false;
    el.focus();
  };
  return className ? (
    <button type="button" ref={focusBack} className={className} {...trigger} />
  ) : (
    <Button size="sm" variant="ghost" ref={focusBack} {...trigger} />
  );
}
