'use client';

import { Menu, X } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { useRef } from 'react';
import { Sidebar } from './sidebar';

/** The sidebar as a drawer below `md`. Native modal dialog: focus trap, Escape and inert page for free. */
export function MobileNav() {
  const t = useTranslations('nav');
  const ref = useRef<HTMLDialogElement>(null);
  const button =
    'grid size-10 place-items-center rounded-lg text-text-muted hover:bg-fill hover:text-text focus-visible:outline-2 focus-visible:outline-focus';
  return (
    <>
      <button
        type="button"
        aria-label={t('openMenu')}
        aria-haspopup="dialog"
        onClick={() => ref.current?.showModal()}
        className={`${button} -ml-2`}
      >
        <Menu aria-hidden className="size-5" />
      </button>
      <dialog
        ref={ref}
        aria-label={t('label')}
        // Close on the backdrop (the dialog itself is the target) and once a page is chosen.
        onClick={(e) => {
          if (e.target === e.currentTarget || (e.target as Element).closest('a')) ref.current?.close();
        }}
        className="m-0 h-dvh max-h-none w-72 max-w-[85vw] border-r border-hairline bg-surface text-text backdrop:bg-black/40"
      >
        <div className="min-h-full">
          <div className="flex h-14 items-center justify-end px-3">
            <button type="button" aria-label={t('closeMenu')} onClick={() => ref.current?.close()} className={button}>
              <X aria-hidden className="size-5" />
            </button>
          </div>
          <Sidebar onNavigate={() => ref.current?.close()} />
        </div>
      </dialog>
    </>
  );
}
