import { describe, expect, it } from 'vitest';
import type { Skill } from '../api/client';
import {
  folderSuggestions,
  sourceKey,
  sourceSuggestions,
  suggestionRows,
} from './sourceSuggestions';

const skill = (over: Partial<Skill>): Skill => ({
  name: 'x',
  kind: 'skill',
  flatName: 'x',
  relPath: 'x',
  sourcePath: '/s/x',
  isInRepo: false,
  ...over,
});

const team = (path: string, installedAt: string) =>
  skill({
    source: `acme/team/skills/${path}`,
    repoUrl: 'https://github.com/acme/team.git',
    branch: 'dev',
    installedAt,
  });

describe('sourceSuggestions', () => {
  it('leaves out the commands CLIs install with, which are not sources to type', () => {
    expect(sourceSuggestions([skill({ source: 'command:rex skill setup#skill=rex' })])).toEqual([]);
  });

  it('merges skills from one repo and branch into one suggestion', () => {
    const [s] = sourceSuggestions([team('a', '2026-01-01'), team('b', '2026-01-02')]);
    expect(s).toMatchObject({ value: 'github.com/acme/team', branch: 'dev', count: 2 });
  });

  it('keeps each branch of a repo apart', () => {
    const main = skill({ source: 'acme/team', repoUrl: 'https://github.com/acme/team.git' });
    expect(sourceSuggestions([team('a', ''), main])).toHaveLength(2);
  });

  it('lists the newest install first', () => {
    const older = skill({ source: '~/old', type: 'local', installedAt: '2025-01-01' });
    const newer = skill({ source: '~/new', type: 'local', installedAt: '2026-01-01' });
    expect(sourceSuggestions([older, newer]).map((s) => s.value)).toEqual(['~/new', '~/old']);
  });

  it('lists git sources before local folders installed later', () => {
    const local = skill({ source: '/work/new', type: 'local', installedAt: '2026-02-01' });
    expect(sourceSuggestions([local, team('a', '2026-01-01')]).map((s) => s.local)).toEqual([
      false,
      true,
    ]);
  });

  it('keeps a non-GitHub clone URL as recorded', () => {
    const gitlab = skill({
      source: 'https://gitlab.com/acme/x.git/a',
      repoUrl: 'https://gitlab.com/acme/x.git',
    });
    expect(sourceSuggestions([gitlab])[0].value).toBe('https://gitlab.com/acme/x.git');
  });

  it('merges a tracked GitHub repo with installs from the same repo', () => {
    const tracked = skill({ source: 'https://github.com/acme/team.git', isInRepo: true });
    const [s] = sourceSuggestions([tracked, team('a', '')].map((i) => ({ ...i, branch: '' })));
    expect(s).toMatchObject({ value: 'github.com/acme/team', tracked: true, count: 2 });
  });

  it('offers the folder of agents picked from this machine, not their files', () => {
    const agent = (name: string) =>
      skill({ source: `/work/pack/agents/${name}.md`, type: 'local-subdir' });
    expect(sourceSuggestions([agent('tutor'), agent('coach')])).toMatchObject([
      { value: '/work/pack/agents', count: 2, paths: [] },
    ]);
  });

  it('marks a folder on this machine as local', () => {
    const local = skill({ source: '~/Downloads/my-skill', type: 'local' });
    expect(sourceSuggestions([local])[0].local).toBe(true);
  });

  it('leaves out items with no recorded source', () => {
    expect(sourceSuggestions([skill({})])).toEqual([]);
  });
});

describe('suggestionRows', () => {
  const suggestions = sourceSuggestions([team('agent-review', ''), team('deploy', '')]);

  it('shows one row per suggestion for an empty field', () => {
    expect(suggestionRows(suggestions, '').map((r) => r.value)).toEqual(['github.com/acme/team']);
  });

  it('adds the matching subfolder under its repo', () => {
    expect(suggestionRows(suggestions, 'agent').map((r) => [r.value, r.sub])).toEqual([
      ['github.com/acme/team', false],
      ['acme/team/skills/agent-review', true],
    ]);
  });

  it('shows a subfolder row without the repo part its repo row already shows', () => {
    expect(suggestionRows(suggestions, 'deploy')[1].label).toBe('…/skills/deploy');
  });

  it('returns nothing when no source matches', () => {
    expect(suggestionRows(suggestions, 'zzz')).toEqual([]);
  });
});

describe('folderSuggestions', () => {
  it('lists linked folders first, then local install folders not linked yet', () => {
    const items = [
      skill({ source: '/work/linked', type: 'local' }),
      skill({ source: '/work/draft', type: 'local' }),
    ];
    const links = [{ name: '_linked', target: '/work/linked' }];
    expect(folderSuggestions(links, items).map((s) => s.value)).toEqual([
      '/work/linked',
      '/work/draft',
    ]);
  });

  it('leaves out git sources', () => {
    expect(folderSuggestions([], [team('a', '')])).toEqual([]);
  });
});

describe('sourceKey', () => {
  it.each([
    ['Owner/Repo/docx', 'https://github.com/owner/repo.git/docx', true],
    ['git@github.com:Owner/Repo.git', 'owner/repo/', true],
    ['owner/repo/docx', 'owner/repo/DOCX', false],
    ['https://github.com/owner/repo//docx', 'https://github.com/owner/repo//DOCX', false],
    ['https://gitlab.com/o/r.git', 'https://gitlab.com/o/R.git', false],
  ])('%s and %s: same is %s', (a, b, same) => {
    expect(sourceKey(a) === sourceKey(b)).toBe(same);
  });
});
