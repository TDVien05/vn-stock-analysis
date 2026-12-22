import type { ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';

/** Base card: small muted title, optional right-hand action, then content. `min-w-0` lets a wide table scroll inside. */
export function Panel({
  title,
  action,
  children,
  className,
}: {
  title: ReactNode;
  action?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={cn('surface min-w-0 p-5', className)}>
      <div className="flex min-h-6 flex-wrap items-center justify-between gap-x-3 gap-y-2">
        <h2 className="text-sm font-semibold tracking-[-0.01em] text-text">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}

/** Shown when a card has no data yet: a dash and a reason, never a fake 0. */
export function EmptyValue({ message }: { message?: string }) {
  return (
    <div className="mt-3">
      <p className="num text-3xl font-semibold tracking-tight text-text-muted">—</p>
      {message && <p className="mt-2 text-xs text-text-muted">{message}</p>}
    </div>
  );
}
