'use client';

import { Eye, TriangleAlert } from 'lucide-react';
import { AiText } from '@/shared/components/ai';
import { TONE_TEXT } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { splitSections, type Line, type SectionId } from '../lib/sections';

// Long sections take the full width; short ones sit side by side.
const WIDE: SectionId[] = ['overview', 'criteria', 'technicals', 'conclusion'];

/** Sections to read with care, and what to follow next, are marked so they stand out from the description. */
const MARKED: Partial<Record<SectionId, { Icon: typeof Eye; tone: 'warn' | 'ai'; dot: string }>> = {
  risks: { Icon: TriangleAlert, tone: 'warn', dot: 'bg-warning' },
  margin: { Icon: TriangleAlert, tone: 'warn', dot: 'bg-warning' },
  watch: { Icon: Eye, tone: 'ai', dot: 'bg-tone-ai' },
};

/**
 * The AI reading, split into its fixed sections so it reads like a report instead of one block of text.
 * Everything is rendered as text (no Markdown, no HTML). Falls back to plain text when the headings are
 * not found.
 */
export function ReadingSections({ text, headings }: { text: string; headings: string[] }) {
  const sections = splitSections(text, headings);
  if (!sections) return <AiText text={text} />;
  return (
    <div className="grid gap-3 lg:grid-cols-2">
      {sections.map((s) => {
        const mark = MARKED[s.id];
        return (
          <section
            key={s.id}
            className={cn('rounded-lg border border-hairline p-4', WIDE.includes(s.id) && 'lg:col-span-2')}
          >
            <h3
              className={cn('flex items-center gap-1.5 text-sm font-semibold', mark && TONE_TEXT[mark.tone])}
            >
              {mark && <mark.Icon aria-hidden className="size-4 shrink-0" />}
              {s.heading}
            </h3>
            <Lines lines={s.lines} dot={mark?.dot ?? 'bg-text-muted'} />
          </section>
        );
      })}
    </div>
  );
}

function Lines({ lines, dot }: { lines: Line[]; dot: string }) {
  const out: React.ReactNode[] = [];
  let items: Line[] = [];
  const flush = (k: number) => {
    if (!items.length) return;
    out.push(
      <ul key={`ul${k}`} className="mt-2 space-y-1.5 text-sm">
        {items.map((l, i) => (
          <li key={i} className="flex gap-2">
            <span aria-hidden className={cn('mt-2 size-1 shrink-0 rounded-full', dot)} />
            <span>
              {l.label && <span className="font-medium">{l.label}: </span>}
              <span className="text-text-muted">{l.text}</span>
            </span>
          </li>
        ))}
      </ul>,
    );
    items = [];
  };
  lines.forEach((l, k) => {
    if (l.kind === 'item') {
      items.push(l);
      return;
    }
    flush(k);
    out.push(
      <p key={k} className="mt-2 text-sm leading-relaxed text-text-muted">
        {l.text}
      </p>,
    );
  });
  flush(lines.length);
  return <>{out}</>;
}
