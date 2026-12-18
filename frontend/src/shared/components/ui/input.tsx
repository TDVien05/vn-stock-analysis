import type { InputHTMLAttributes, Ref } from 'react';
import { cn } from '@/shared/utils/cn';

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  invalid?: boolean;
  ref?: Ref<HTMLInputElement>;
}

export function Input({ className, invalid, ...props }: InputProps) {
  return (
    <input
      aria-invalid={invalid || undefined}
      className={cn(
        'h-10 w-full rounded-lg border bg-surface-2 px-3 text-sm text-text placeholder:text-text-muted',
        'transition-[border-color] duration-150 ease-apple',
        'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-focus',
        invalid ? 'border-danger' : 'border-hairline hover:border-text-muted/40',
        className,
      )}
      {...props}
    />
  );
}
