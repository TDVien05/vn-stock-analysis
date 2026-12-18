import { useTranslations } from 'next-intl';
import { cn } from '@/shared/utils/cn';

/** Fixed notice that goes with every block of AI content. It cannot be hidden (BUSINESS.md §4). */
export function AiDisclaimer({ className }: { className?: string }) {
  const t = useTranslations('common');
  return <p className={cn('text-xs text-text-muted', className)}>{t('aiDisclaimer')}</p>;
}
