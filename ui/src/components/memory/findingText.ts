import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import { archiveKept, isSourceFinding } from './memoryView';
import type { NoteFix } from './noteFixes';

type Translate = ReturnType<typeof useT>;

/**
 * Which strings tell a finding, and the file and heading of a watched source. A source that could
 * not be checked says why only for the reasons known here: a heading is called missing only when
 * the file was read without it, and a file that could not be read is never called missing.
 */
function findingCase(f: MemoryFinding) {
  const target = f.target ?? '';
  // A heading may hold a `#` of its own; a path does not.
  const at = target.indexOf('#');
  const file = at < 0 ? target : target.slice(0, at);
  const heading = at < 0 ? '' : target.slice(at + 1);
  const why =
    f.code !== 'source_missing'
      ? ''
      : f.reason === 'heading_missing' && heading
        ? '.heading_missing'
        : f.reason === 'file_unavailable'
          ? '.file_unavailable'
          : '';
  return { key: `memory.fix.${f.code}${why}`, file, heading };
}

/** How a finding is told: in one line, as a question to answer, and what each way out does. */
export function findingText(f: MemoryFinding, notes: MemoryNote[], t: Translate) {
  const name = (path: string) => notes.find((note) => note.path === path)?.title || path;
  const list = (paths: string[]) => paths.map(name).join(t('instructions.shared.listSep'));
  const others = f.paths.filter((path) => path !== f.path);
  const known = [
    'broken_link',
    'archived_link',
    'review_due',
    'unindexed',
    'duplicate',
    'large_index',
    'index_error',
    'unreadable',
    'source_changed',
    'source_missing',
  ];
  // The reason of a watched source picks its strings below; it has no line of its own to look up.
  const source = isSourceFinding(f);
  const reason =
    f.reason && !source ? t(`memory.check.reason.${f.reason}`, undefined, f.detail) : f.detail;
  const { key, file, heading } = findingCase(f);
  const values = {
    file,
    heading,
    verified: f.review?.verified ?? '',
    due: f.review?.due ?? '',
    name: name(f.path),
    path: f.path,
    target: f.target ?? '',
    names: list(others.length > 0 ? f.paths : [f.path]),
    chars: f.chars ?? 0,
    limit: f.limit ?? 0,
    count: f.paths.length,
  };
  const all = f.code === 'unindexed' && f.paths.length > 1 ? 'All' : '';
  return {
    title: t(`${key}.title${all}`, values, reason),
    problem: known.includes(f.code) ? t(`${key}.problem${all}`, values) : reason,
    // INDEX.md and LEARNED.md cannot be archived, so their advice does not offer it.
    reason:
      f.code === 'source_missing' && archiveKept(f.path)
        ? t('memory.fix.source_missing.reasonKept')
        : t(`${key}.reason`, values, f.detail),
    /** What the second part is called where it says what to do next: nothing here fixes a source. */
    reasonTitle: source ? t('memory.fix.sourceAdvice') : undefined,
    /** The button that goes ahead. */
    action: (fix: NoteFix) =>
      t(
        f.code === 'broken_link'
          ? `memory.fix.broken_link.${fix.id}`
          : `memory.fix.${f.code}.action`,
      ),
    /** The label and hint of one way out. */
    option: (fix: NoteFix) => {
      if (f.code !== 'duplicate')
        return {
          label: t(`memory.fix.broken_link.${fix.id}Label`, { name: name(fix.path ?? '') }),
          description: t(`memory.fix.broken_link.${fix.id}Hint`),
        };
      const rest = f.paths.filter((path) => path !== fix.path);
      return {
        label: t('memory.fix.duplicate.keep', { name: name(fix.path ?? '') }),
        description: t('memory.fix.duplicate.point', { names: list(rest) }),
      };
    },
  };
}

/** The line over a note about what is wrong with it. */
export function findingNotice(
  finding: MemoryFinding,
  same: number,
  path: string,
  notes: MemoryNote[],
  t: Translate,
) {
  const name = (at: string) => notes.find((note) => note.path === at)?.title || at;
  if (finding.code === 'broken_link')
    return t(plural('memory.fix.broken_link.notice', same), { count: same });
  if (finding.code === 'duplicate') {
    const other = finding.paths.find((at) => at !== path);
    return other
      ? t('memory.fix.duplicate.notice', { name: name(other) })
      : t('memory.fix.duplicate.noticeSame');
  }
  if (finding.code === 'replacement')
    return t(`memory.check.reason.${finding.reason}`, undefined, finding.detail);
  return t(`${findingCase(finding).key}.notice`, undefined, finding.detail);
}
