/** What someone writes about unfinished work, one field per heading of the server's template. */
export interface HandoffForm {
  goal: string;
  done: string;
  tried: string;
  next: string;
  verify: string;
}

// The headings of `HandoffTemplate` in internal/memory/handoff.go, in its order.
export const HANDOFF_HEADINGS: readonly (readonly [keyof HandoffForm, string])[] = [
  ['goal', 'Goal'],
  ['done', 'Done'],
  ['tried', 'Failed attempts'],
  ['next', 'Next step'],
  ['verify', 'Verification'],
];

export const emptyHandoffForm: HandoffForm = {
  goal: '',
  done: '',
  tried: '',
  next: '',
  verify: '',
};

/** The handoff's Markdown. A field left empty has no heading. */
export const handoffMarkdown = (form: HandoffForm) =>
  HANDOFF_HEADINGS.filter(([field]) => form[field].trim())
    .map(([field, heading]) => `## ${heading}\n\n${form[field].trim()}\n`)
    .join('\n');

export interface HandoffSection {
  /** The template's field this section is, when its heading is one of them. */
  field?: keyof HandoffForm;
  /** Its heading as written, for any other. Text before the first heading has none. */
  heading?: string;
  body: string;
}

/** A handoff cut at its headings, the next step first. Agents write these freely, so whatever does
 *  not follow the template is kept as it was written. */
export function handoffSections(content: string): HandoffSection[] {
  const fields = new Map(HANDOFF_HEADINGS.map(([field, name]) => [name.toLowerCase(), field]));
  const sections: (HandoffSection & { level: number; lines: string[] })[] = [
    { level: 7, lines: [], body: '' },
  ];
  let fence = '';
  for (const line of content.split(/\r?\n/)) {
    const mark = /^ {0,3}(`{3,}|~{3,})/.exec(line)?.[1];
    if (mark) {
      if (!fence) fence = mark;
      else if (mark.startsWith(fence)) fence = '';
    }
    const current = sections[sections.length - 1];
    const heading = fence || mark ? null : /^ {0,3}(#{1,6})\s+(.*?)[\s#]*$/.exec(line);
    const field = heading ? fields.get(heading[2].toLowerCase()) : undefined;
    // A smaller heading belongs to the section it is in, unless the template has it.
    if (heading && (field || heading[1].length <= current.level))
      sections.push({
        level: heading[1].length,
        lines: [],
        body: '',
        ...(field ? { field } : { heading: heading[2] }),
      });
    else current.lines.push(line);
  }
  const all = sections
    .map(({ field, heading, lines }) => ({ field, heading, body: lines.join('\n').trim() }))
    // An empty template heading says nothing. Any other heading was written on purpose.
    .filter(({ heading, body }) => body || heading);
  return [...all.filter((s) => s.field === 'next'), ...all.filter((s) => s.field !== 'next')];
}

/** The first line of a section as plain text, without its list mark. */
const firstLine = (body = '') =>
  (body.split('\n').find((line) => line.trim()) ?? '').trim().replace(/^(?:[-*+]|\d+\.)\s+/, '');

/** A handoff in two lines: what it is for, and what comes next. */
export function handoffSummary(content: string) {
  const sections = handoffSections(content);
  const line = (field: keyof HandoffForm) =>
    firstLine(sections.find((s) => s.field === field)?.body);
  const next = line('next');
  const other = sections.find((s) => s.field !== 'next');
  return { goal: line('goal') || firstLine(other?.body) || other?.heading || next, next };
}
