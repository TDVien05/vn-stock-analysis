import { CircleAlert, CircleCheck, TriangleAlert } from 'lucide-react';
import type { ComponentPropsWithRef } from 'react';
import { cn } from '@/shared/utils/cn';

const KINDS = {
  /** Something worked. */
  success: { Icon: CircleCheck, box: 'border-tone-good/40 bg-tone-good/10', icon: 'text-tone-good' },
  /** Still usable, but read it with care: old data, a changed number. */
  warning: { Icon: TriangleAlert, box: 'border-warning/40 bg-warning/10', icon: 'text-warning' },
  /** It failed. */
  danger: { Icon: CircleAlert, box: 'border-danger/40 bg-danger/10 text-danger', icon: 'text-danger' },
};

/** A message in a tinted box: icon and colour give the kind, the text says what happened. */
export function Notice({
  kind,
  children,
  className,
  ...props
}: { kind: keyof typeof KINDS } & ComponentPropsWithRef<'div'>) {
  const { Icon, box, icon } = KINDS[kind];
  return (
    <div
      role={kind === 'danger' ? 'alert' : 'status'}
      className={cn('flex gap-2 rounded-lg border px-3 py-2 text-sm', box, className)}
      {...props}
    >
      <Icon aria-hidden className={cn('mt-0.5 size-4 shrink-0', icon)} />
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}
