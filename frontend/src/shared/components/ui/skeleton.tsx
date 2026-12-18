import { cn } from '@/shared/utils/cn';

/** Loading placeholder. The global reduced-motion rule stops its pulse. */
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden className={cn('animate-pulse rounded-md bg-fill', className)} />;
}
