/**
 * The reading is written under fixed headings that the backend chose (insight/application/prompts.go,
 * `sections`) and returns with the reading, in order. The section ids follow that order; the margin
 * section exists only when the reader uses margin. Admin readings end with a conclusion section.
 */
export type SectionId =
  | 'overview'
  | 'criteria'
  | 'technicals'
  | 'risks'
  | 'watch'
  | 'margin'
  | 'principles'
  | 'conclusion';

/** The conclusion heading the backend uses (insight/application/prompts.go, ConclusionHeading). */
const CONCLUSION = new Set(['kết luận', 'conclusion']);

const BASE: SectionId[] = ['overview', 'criteria', 'technicals', 'risks', 'watch'];

function idsFor(count: number): SectionId[] {
  return count >= 7 ? [...BASE, 'margin', 'principles'] : [...BASE, 'principles'];
}

export type Line = { kind: 'item' | 'text'; label?: string; text: string };
export type Section = { id: SectionId; heading: string; lines: Line[] };

/** Strips what models add around a heading line: "##", "**", "1." / "1)", a trailing colon. */
const norm = (s: string) =>
  s
    .trim()
    .replace(/^#+\s*/, '')
    .replace(/^\*\*(.*)\*\*$/, '$1')
    .replace(/^\d+[.)]\s+/, '')
    .replace(/^\*\*(.*)\*\*$/, '$1')
    .replace(/[:：]\s*$/, '')
    .trim()
    .toLowerCase();

/**
 * Splits the reading on its headings. Returns null when fewer than two are found, so the caller can fall
 * back to plain text. The heading shown is the canonical one, not the model's line. Nothing is read as
 * Markdown or HTML: lines stay text.
 */
export function splitSections(text: string, headings: string[]): Section[] | null {
  if (headings.length < 2) return null;
  const wanted = headings.map(norm);
  const conclusion = CONCLUSION.has(wanted[wanted.length - 1]);
  const ids: SectionId[] = conclusion
    ? [...idsFor(headings.length - 1), 'conclusion']
    : idsFor(headings.length);
  const out: Section[] = [];
  let current: Section | null = null;
  const preface: string[] = [];
  for (const raw of text.split(/\r?\n/)) {
    const idx = raw.trim().length <= 80 ? wanted.indexOf(norm(raw)) : -1;
    if (idx >= 0) {
      current = { id: ids[idx] ?? 'overview', heading: headings[idx], lines: [] };
      out.push(current);
      continue;
    }
    if (!raw.trim()) continue;
    if (current) current.lines.push(parseLine(raw, current.id));
    else preface.push(raw);
  }
  if (out.length < 2) return null;
  if (preface.length) out[0].lines.unshift(...preface.map((l) => parseLine(l, out[0].id)));
  return out;
}

/**
 * "- x" and "1. x" are list items. "Label: rest" keeps its short label apart, but only in the criteria
 * section or on a list item, so an ordinary sentence with a colon stays a sentence.
 */
export function parseLine(raw: string, section: SectionId): Line {
  let s = raw.trim();
  let kind: Line['kind'] = 'text';
  const bullet = s.match(/^([-•*]|\d+[.)])\s+/);
  if (bullet) {
    kind = 'item';
    s = s.slice(bullet[0].length);
  }
  s = s.replace(/^\*\*([^*]+)\*\*/, '$1');
  if ((kind === 'item' && section !== 'conclusion') || section === 'criteria') {
    const m = s.match(/^([^:：]{2,60})[:：]\s+(.+)$/);
    if (m && !/\d$/.test(m[1])) return { kind: 'item', label: m[1].trim(), text: m[2] };
  }
  return { kind, text: s };
}
