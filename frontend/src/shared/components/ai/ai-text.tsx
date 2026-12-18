import { cn } from '@/shared/utils/cn';

/** AI output as plain text: paragraphs and line breaks only, never HTML or Markdown. */
export function AiText({ text, className }: { text: string; className?: string }) {
  return <div className={cn('whitespace-pre-line text-sm leading-relaxed', className)}>{text}</div>;
}
