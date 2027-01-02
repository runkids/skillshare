import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import { HIDDEN_PATH, isSourceFinding } from './memoryView';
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
  const nameless = f.code === 'sensitive_note' && f.path === HIDDEN_PATH ? '.hidden' : '';
  const how = f.code === 'metadata' ? `.${f.reason}` : why || nameless;
  return { key: `memory.fix.${f.code}${how}`, file, heading };
}

/** The index a finding is about: the one an unlisted note is missing from, or the finding's own. */
const indexOf = (f: MemoryFinding) => (f.code === 'unindexed' ? (f.target ?? f.path) : f.path);

/** How a finding is told: in one line, as a question to answer, and what each way out does. */
export function findingText(f: MemoryFinding, notes: MemoryNote[], t: Translate) {
  // A title is text of the note, so it may be the very value to keep back.
  const name = (path: string) =>
    (f.code !== 'sensitive_note' && notes.find((note) => note.path === path)?.title) || path;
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
    'index_conflict',
    'metadata',
    'unreadable',
    'source_changed',
    'source_missing',
    'legacy_replacement',
    'sensitive_note',
    'suspicious_note',
  ];
  // The reason of a watched source picks its strings below; it has no line of its own to look up.
  const source = isSourceFinding(f);
  const reason =
    f.reason && !source && f.code !== 'metadata'
      ? t(`memory.check.reason.${f.reason}`, undefined, f.detail)
      : f.detail;
  const { key, file, heading } = findingCase(f);
  const values = {
    file,
    heading,
    index: indexOf(f),
    due: f.review?.due ?? '',
    name: name(f.path),
    path: f.path,
    target: f.target ?? '',
    // Two indexes are told apart by their file, not by a title.
    names:
      f.code === 'index_conflict'
        ? f.paths.join(t('instructions.shared.listSep'))
        : list(others.length > 0 ? f.paths : [f.path]),
    line: f.start ?? '',
    chars: f.chars ?? 0,
    limit: f.limit ?? 0,
    count: f.paths.length,
  };
  // The link of a chain without a current version is right; its last note is what is retired.
  const ended = f.reason === 'replacement_deprecated' ? 'Deprecated' : '';
  const offersArchive =
    ended ||
    f.code === 'review_due' ||
    f.code === 'source_missing' ||
    f.reason === 'archive_inactive';
  const keptAdvice =
    offersArchive && notes.find((note) => note.path === f.path)?.kept
      ? source
        ? 'memory.fix.source_missing.reasonKept'
        : `${key}.reason${ended}Kept`
      : '';
  const all = f.code === 'unindexed' && f.paths.length > 1 ? 'All' : '';
  return {
    title: t(`${key}.title${all || ended}`, values, reason),
    problem: known.includes(f.code) ? t(`${key}.problem${all}`, values, f.detail) : reason,
    // Some files cannot be archived, so their advice does not offer it.
    reason: keptAdvice
      ? t(keptAdvice)
      : // The link is right here; the note it leads to is the one to finish.
        f.reason === 'replacement_skipped'
        ? t('memory.fix.replacement.reasonSkipped')
        : t(`${key}.reason${ended}`, values, f.detail),
    /** What the second part is called where it says what to do next: nothing here fixes these. */
    reasonTitle:
      source ||
      f.code === 'legacy_replacement' ||
      f.code === 'sensitive_note' ||
      f.code === 'suspicious_note'
        ? t('memory.fix.sourceAdvice')
        : undefined,
    /** The button that goes ahead. */
    action: (fix: NoteFix) =>
      t(
        f.code === 'broken_link'
          ? `memory.fix.broken_link.${fix.id}`
          : `memory.fix.${f.code}.action`,
        values,
      ),
    /** The label and hint of one way out. */
    option: (fix: NoteFix) => {
      if (f.code === 'review_due')
        return {
          label: t('memory.review.in', { count: fix.id }),
          description: fix.date ?? '',
        };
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
  return t(`${findingCase(finding).key}.notice`, { index: indexOf(finding) }, finding.detail);
}
