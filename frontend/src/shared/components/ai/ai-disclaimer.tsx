import { Sparkles } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { cn } from '@/shared/utils/cn';

/** Fixed notice that goes with every block of AI content. It cannot be hidden (BUSINESS.md §4). The violet mark is the app-wide sign of AI text. */
export function AiDisclaimer({ className }: { className?: string }) {
  const t = useTranslations('common');
  return (
    <p className={cn('text-xs text-text-muted', className)}>
      <Sparkles aria-hidden className="mr-1.5 inline size-3.5 align-text-bottom text-tone-ai" />
      {t('aiDisclaimer')}
    </p>
  );
}
