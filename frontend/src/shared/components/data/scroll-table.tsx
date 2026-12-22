import type { ReactNode } from 'react';
import { cn } from '@/shared/utils/cn';

/** Frame of a table that may be wider than its card: scrolls sideways, by keyboard too. */
export function ScrollTable({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div
      role="region"
      aria-label={label}
      tabIndex={0}
      className={cn(
        'relative overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus',
        className,
      )}
    >
      {children}
    </div>
  );
}

// Opaque, so the other columns pass under it. The edge is a pseudo-element and the background is clipped
// because collapsed borders stay behind when a sticky cell moves.
const sticky =
  'sticky left-0 z-1 bg-clip-padding after:absolute after:inset-y-0 after:right-0 after:w-px after:bg-hairline xl:after:hidden';
/** Classes of the column that stays in view (DESIGN.md B12); a row that is a `group` tints it on hover. */
export const STICKY_HEAD = `${sticky} bg-surface-2`;
export const STICKY_CELL = `${sticky} bg-surface from-fill/60 to-fill/60 group-hover:bg-linear-to-r`;
