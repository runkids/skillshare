import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import type { NoteFix } from './noteFixes';

type Translate = ReturnType<typeof useT>;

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
  ];
  const reason = f.reason ? t(`memory.check.reason.${f.reason}`, undefined, f.detail) : f.detail;
  const values = {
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
    title: t(`memory.fix.${f.code}.title${all}`, values, reason),
    problem: known.includes(f.code) ? t(`memory.fix.${f.code}.problem${all}`, values) : reason,
    reason: t(`memory.fix.${f.code}.reason`, values, f.detail),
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
  return t(`memory.fix.${finding.code}.notice`, undefined, finding.detail);
}
