import type { ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';

export function Section({
  id,
  className,
  children,
}: {
  id?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section id={id} data-reveal className={cn('scroll-mt-16', className)}>
      {children}
    </section>
  );
}

/** Left-aligned editorial section header: optional mono eyebrow, tight title, optional lead and right-side action. */
export function SectionHeading({
  eyebrow,
  title,
  lead,
  action,
}: {
  eyebrow?: string;
  title: string;
  lead?: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-10 gap-y-4">
      <div className="max-w-2xl">
        {eyebrow && (
          <p className="font-mono text-xs font-medium tracking-[0.06em] text-text-muted uppercase">
            {eyebrow}
          </p>
        )}
        <h2 className="mt-2 text-[28px] leading-[1.15] font-semibold tracking-[-0.03em] text-balance text-text sm:text-[36px]">
          {title}
        </h2>
        {lead && (
          <p className="mt-3 text-[15px] leading-6 text-pretty text-text-muted sm:text-base">{lead}</p>
        )}
      </div>
      {action}
    </div>
  );
}

/** Link buttons. Same shape as the app's Button (rounded-lg), black primary and white bordered secondary. */
export const linkButton = {
  base: 'inline-flex items-center justify-center gap-2 rounded-lg font-medium transition-[opacity,background-color,border-color] duration-150 ease-apple focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus',
  md: 'h-11 px-5 text-sm',
  sm: 'h-9 px-3.5 text-[13px]',
  primary: 'bg-primary text-primary-text hover:opacity-88',
  secondary: 'border border-hairline bg-surface text-text hover:bg-fill',
};
