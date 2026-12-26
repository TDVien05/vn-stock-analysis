'use client';

import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { Link } from '@/i18n/navigation';
import type messages from '@/i18n/messages/vi.json';
import { cn } from '@/shared/utils/cn';

export type GlossaryId = keyof (typeof messages)['glossary'];

/**
 * A financial term that links to its entry on the glossary page (reused in a named tab so the user
 * does not lose form input or AI output in the current tab).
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
  const t = useTranslations('glossaryPage');

  return (
    <Link
      href={`/glossary#${id}`}
      target="glossary"
      title={t('openTerm')}
      className={cn(
        'cursor-pointer rounded-sm underline decoration-text-muted/50 decoration-dotted underline-offset-4 transition-colors hover:text-text hover:decoration-text focus-visible:outline-2 focus-visible:outline-focus',
        className,
      )}
    >
      {children}
    </Link>
  );
}
