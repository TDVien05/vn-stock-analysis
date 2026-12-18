import { cn } from '@/shared/utils/cn';

/** Inline validation message under a field. System errors use `danger`, never price colours. */
export function FieldError({ id, message, className }: { id: string; message?: string; className?: string }) {
  if (!message) return null;
  return (
    <p id={id} className={cn('text-xs text-danger', className)}>
      {message}
    </p>
  );
}
