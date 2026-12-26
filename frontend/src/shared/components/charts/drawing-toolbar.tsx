'use client';

import { Minus, Percent, Rows2, Slash, Square, Trash2 } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { TOOL_POINTS, type Drawing, type DrawingKind } from './drawings';
import { ConfirmDelete } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';

const TOOLS = Object.keys(TOOL_POINTS) as DrawingKind[];

const TOOL_ICONS: Record<DrawingKind, typeof Slash> = {
  trend: Slash,
  level: Minus,
  channel: Rows2,
  box: Square,
  fib: Percent,
};

function instructionKey(kind: DrawingKind): 'twoPoint' | 'level' | 'channel' {
  if (kind === 'level' || kind === 'channel') return kind;
  return 'twoPoint';
}

/** The drawing tools; the chosen one stays pressed until a drawing is finished. */
export function DrawingToolbar({
  tool,
  onTool,
}: {
  tool: DrawingKind | null;
  onTool: (t: DrawingKind | null) => void;
}) {
  const t = useTranslations('common.chartDraw');

  return (
    <div role="group" aria-label={t('toolbarLabel')} className="flex flex-wrap items-center gap-1.5">
      {TOOLS.map((kind) => {
        const Icon = TOOL_ICONS[kind];
        const active = tool === kind;
        return (
          <button
            key={kind}
            type="button"
            aria-pressed={active}
            onClick={() => onTool(active ? null : kind)}
            className={cn(
              'inline-flex h-9 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-focus sm:h-7',
              active
                ? 'border-text/40 bg-fill text-text'
                : 'border-hairline text-text-muted hover:text-text',
            )}
          >
            <Icon aria-hidden className="size-3.5 shrink-0" />
            <span>{t(`tools.${kind}`)}</span>
            {active && <span aria-hidden>✓</span>}
          </button>
        );
      })}
    </div>
  );
}

/** How to use the chosen tool. */
export function DrawingHint({ tool }: { tool: DrawingKind }) {
  const t = useTranslations('common.chartDraw');
  return <span role="status">{t(`instructions.${instructionKey(tool)}`)}</span>;
}

/**
 * The drawings as a list: the keyboard and screen-reader way to select and delete them, as the svg is one image.
 * It sits under the chart, so a new drawing does not move the chart.
 */
export function DrawingList({
  drawings,
  selectedId,
  onSelect,
  onDelete,
  onClear,
  describe,
}: {
  drawings: Drawing[];
  selectedId: string | null;
  onSelect: (id: string | null) => void;
  onDelete: (id: string) => void;
  onClear: () => void;
  describe: (d: Drawing) => string;
}) {
  const t = useTranslations('common.chartDraw');

  if (drawings.length === 0) return null;
  return (
    <div className="mt-3 flex flex-wrap items-start gap-2">
      <div
        role="region"
        aria-label={t('listLabel')}
        tabIndex={0}
        className="flex max-h-36 w-full min-w-0 flex-col gap-1 overflow-y-auto rounded-lg border border-hairline p-1 sm:w-auto sm:flex-1 focus-visible:outline-2 focus-visible:outline-focus"
      >
        {drawings.map((d) => {
          const Icon = TOOL_ICONS[d.kind];
          const selected = selectedId === d.id;
          const name = t(`tools.${d.kind}`);
          const detail = describe(d);
          return (
            <div key={d.id} className="flex items-center gap-1">
              <button
                type="button"
                aria-pressed={selected}
                onClick={() => onSelect(selected ? null : d.id)}
                className={cn(
                  'inline-flex min-h-9 min-w-0 flex-1 items-center gap-1.5 rounded-lg border px-2 text-left text-xs transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-focus sm:min-h-7',
                  selected
                    ? 'border-text/40 bg-fill font-medium text-text'
                    : 'border-transparent text-text-muted hover:bg-fill/50 hover:text-text',
                )}
              >
                <Icon aria-hidden className="size-3.5 shrink-0" />
                <span className="shrink-0">{name}</span>
                {detail && <span className="num truncate text-text-muted">{detail}</span>}
                {selected && (
                  <span aria-hidden className="ml-auto shrink-0">
                    ✓
                  </span>
                )}
              </button>
              <button
                type="button"
                aria-label={t('delete', { name: detail ? `${name} ${detail}` : name })}
                onClick={() => onDelete(d.id)}
                className="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border border-hairline text-text-muted transition-colors duration-150 hover:text-danger focus-visible:outline-2 focus-visible:outline-focus sm:size-7"
              >
                <Trash2 aria-hidden className="size-3.5" />
              </button>
            </div>
          );
        })}
      </div>
      <ConfirmDelete onConfirm={onClear}>{t('clearAll')}</ConfirmDelete>
    </div>
  );
}
