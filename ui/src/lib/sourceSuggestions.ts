import type { Skill, SourceLink } from '../api/client';

/** A source installed from before, offered in a field that takes a source or a folder. */
export interface SourceSuggestion {
  /** What picking it puts in the field. */
  value: string;
  /** The branch picking it fills in; '' is the default branch. */
  branch: string;
  /** A folder on this machine rather than a git repo. */
  local: boolean;
  /** Installed as a tracked repo. */
  tracked: boolean;
  /** Installed items from it; 0 for a linked folder. */
  count: number;
  /** The recorded sources below `value` (a repo's subfolders), each with its item count. */
  paths: { value: string; count: number }[];
}

/** One row of the open list: a suggestion, or one of its `paths` when the typed text matches it. */
export interface SuggestionRow extends Omit<SourceSuggestion, 'paths'> {
  /** A subfolder row, shown under its repo. */
  sub: boolean;
  /** What the row shows: a subfolder row drops the repo part its row above already shows. */
  label: string;
}

// An HTTPS GitHub clone URL reads as the shorthand people type; any other URL stays as recorded.
function repoValue(repoUrl: string): string {
  const github = repoUrl.match(/^https:\/\/github\.com\/([^/]+\/[^/]+?)(?:\.git)?\/?$/i);
  return github ? `github.com/${github[1]}` : repoUrl;
}

// An agent picked from a folder records its own file, which cannot be installed from; its folder can.
const localFolder = (s: string) => s.replace(/\/[^/]+\.md$/i, '');

const trimSlash = (s: string) => s.trim().replace(/\/+$/, '');

/**
 * The sources `items` were installed from, one per repo and branch: git sources, then local
 * folders, each newest install first.
 * Items with no recorded source (made here, or linked) are left out.
 */
export function sourceSuggestions(items: Skill[]): SourceSuggestion[] {
  const groups = new Map<string, SourceSuggestion & { latest: string }>();
  for (const item of items) {
    const recorded = item.source?.trim();
    // A CLI's command is typed as it is, not as the source it is recorded as.
    if (!recorded || recorded.startsWith('command:')) continue;
    const local = !item.repoUrl && Boolean(item.type?.startsWith('local'));
    const source = local ? localFolder(recorded) : recorded;
    // A tracked repo records its clone URL as the source, with no repoUrl.
    const repo = item.repoUrl || (item.isInRepo ? trimSlash(source) : '');
    const value = repo ? repoValue(repo) : trimSlash(source);
    const branch = item.branch ?? '';
    const key = `${value}\n${branch}`;
    let group = groups.get(key);
    if (!group) {
      group = { value, branch, local, tracked: false, count: 0, paths: [], latest: '' };
      groups.set(key, group);
    }
    group.count++;
    group.tracked ||= item.isInRepo;
    if ((item.installedAt ?? '') > group.latest) group.latest = item.installedAt!;
    const path = trimSlash(source);
    if (path !== value) {
      const seen = group.paths.find((p) => p.value === path);
      if (seen) seen.count++;
      else group.paths.push({ value: path, count: 1 });
    }
  }
  return [...groups.values()]
    .sort((a, b) => Number(a.local) - Number(b.local) || b.latest.localeCompare(a.latest))
    .map(({ latest: _latest, ...s }) => s);
}

/**
 * Folders to link: the ones already linked, to fill in and edit, then local folders skills were
 * installed from that are not linked yet.
 */
export function folderSuggestions(links: SourceLink[], items: Skill[]): SourceSuggestion[] {
  const linked = links.map((l): SourceSuggestion => ({
    value: trimSlash(l.target),
    branch: '',
    local: true,
    tracked: false,
    count: 0,
    paths: [],
  }));
  const installed = sourceSuggestions(items).filter(
    (s) => s.local && !linked.some((l) => l.value === s.value),
  );
  return [...linked, ...installed];
}

/** The rows to show for `query`: every suggestion when it is empty, else those it matches, with matching subfolders under them. */
export function suggestionRows(suggestions: SourceSuggestion[], query: string): SuggestionRow[] {
  const needle = query.trim().toLowerCase();
  const row = (s: SourceSuggestion, value: string, count: number, sub: boolean): SuggestionRow => {
    // A GitHub source may be recorded as owner/repo/… under a github.com/owner/repo row.
    const base = [s.value, s.value.replace(/^github\.com\//, '')].find((b) =>
      value.startsWith(`${b}/`),
    );
    return {
      value,
      branch: s.branch,
      local: s.local,
      tracked: s.tracked,
      count,
      sub,
      label: sub && base ? `…${value.slice(base.length)}` : value,
    };
  };
  if (!needle) return suggestions.map((s) => row(s, s.value, s.count, false));
  const rows: SuggestionRow[] = [];
  for (const s of suggestions) {
    const paths = s.paths.filter((p) => p.value.toLowerCase().includes(needle));
    if (s.value.toLowerCase().includes(needle) || paths.length > 0) {
      rows.push(row(s, s.value, s.count, false));
    }
    for (const p of paths) rows.push(row(s, p.value, p.count, true));
  }
  return rows;
}

/**
 * One key for the ways to write a source: GitHub ignores the case of the owner and the
 * repository, but two folders of a repository can differ in case only.
 */
export function sourceKey(source: string): string {
  const value = source.trim().replace(/\/+$/, '');
  const github =
    value.match(/^(?:(?:https?:\/\/)?(?:www\.)?github\.com\/|git@github\.com:)(.+)$/i)?.[1] ??
    (/^[^/:.]+\/[^/]+/.test(value) ? value : null);
  if (!github) return value;
  const path = github.replace(/\.git(?=\/|$)/i, '');
  return `github:${path.replace(/^[^/]+\/[^/]+/, (repo) => repo.toLowerCase())}`;
}
