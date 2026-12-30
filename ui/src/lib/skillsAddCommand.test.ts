import { describe, expect, it } from 'vitest';
import { hubEntryRequest, parseSkillsAddCommand, requestedSkills } from './skillsAddCommand';

describe('requestedSkills', () => {
  const at = (path: string, name = path.split('/').pop() ?? path) => ({ name, path });
  const repo = [at('docx'), at('other/docx'), at('old/pdf'), at('skills/pdf'), at('skills/Review')];
  const paths = (skills: string[], items = repo, hub = true) => {
    const asked = requestedSkills({ source: 'o/r', skills, hub }, 'o/r', items);
    return asked && { ...asked, picked: asked.picked.map((i) => i.path) };
  };

  // The same table as `namedSkill` in cmd/skillshare/search_batch.go.
  it.each([
    ['the only skill of that name, in any letter case', 'review', ['skills/Review'], [], []],
    ['a skill by its path', 'other/docx', ['other/docx'], [], []],
    ['the skill at that path when others share its name', 'docx', ['docx'], [], []],
    ['none of several with the name when no path matches', 'pdf', [], ['pdf'], []],
    ['nothing for a path in other letter case', 'OTHER/docx', [], [], ['OTHER/docx']],
    ['nothing when the skill is gone', 'renamed', [], [], ['renamed']],
  ])('picks %s', (_, skill, picked, shared, missing) => {
    expect(paths([skill])).toEqual({ picked, shared, missing });
  });

  it('prefers a name over the path of another skill', () => {
    expect(paths(['a'], [at('b', 'a'), at('a', 'b')])?.picked).toEqual(['b']);
  });

  it('judges every skill of a command on its own', () => {
    expect(paths(['review', 'pdf', 'docx', 'gone'], repo, false)).toEqual({
      picked: ['docx', 'skills/Review'],
      shared: ['pdf'],
      missing: ['gone'],
    });
  });

  it('takes a source that is one skill for the skill its hub entry names', () => {
    const items = [at('.', 'repo')];
    expect(requestedSkills(hubEntryRequest(' o/r ', 'renamed'), 'o/r', items)?.picked).toEqual(
      items,
    );
  });

  it('does not take the top skill of a source with more skills for another name', () => {
    expect(paths(['renamed'], [at('.', 'repo'), at('skills/pdf')])?.picked).toEqual([]);
  });

  it('does not take the only skill for another name', () => {
    expect(paths(['renamed'], [at('skills/pdf')])?.picked).toEqual([]);
  });

  it('does not take a one-skill source for another name in a pasted command', () => {
    expect(paths(['renamed'], [at('.', 'repo')], false)?.picked).toEqual([]);
  });

  it('keeps the default for another source', () => {
    expect(requestedSkills({ source: 'o/r', skills: ['docx'] }, 'o/other', repo)).toBeNull();
  });

  it('keeps the default for a hub entry that names no skill', () => {
    expect(requestedSkills(hubEntryRequest('o/r'), 'o/r', repo)).toBeNull();
  });

  it('keeps the default when no skill is named', () => {
    expect(
      requestedSkills(parseSkillsAddCommand(`npx skills add o/r --skill '*'`), 'o/r', repo),
    ).toBeNull();
  });
});

describe('parseSkillsAddCommand', () => {
  it('reads the source from a plain command', () => {
    expect(parseSkillsAddCommand('npx skills add mattpocock/skills')).toEqual({
      source: 'mattpocock/skills',
      skills: [],
    });
  });

  it('reads --skill=name with a versioned package', () => {
    expect(
      parseSkillsAddCommand('npx skills@latest add mattpocock/skills --skill=codebase-design'),
    ).toEqual({ source: 'mattpocock/skills', skills: ['codebase-design'] });
  });

  it('reads repeated and variadic skill flags', () => {
    expect(parseSkillsAddCommand('npx skills add owner/repo --skill a -s b c')).toEqual({
      source: 'owner/repo',
      skills: ['a', 'b', 'c'],
    });
  });

  it('treats a quoted wildcard as no pick', () => {
    expect(parseSkillsAddCommand(`npx skills add owner/repo --skill '*'`)).toEqual({
      source: 'owner/repo',
      skills: [],
    });
  });

  it('drops agent names and location flags', () => {
    expect(
      parseSkillsAddCommand('npx -y skills add owner/repo -g -a claude-code codex -y'),
    ).toEqual({ source: 'owner/repo', skills: [] });
  });

  it('accepts other runners and a shell prompt', () => {
    expect(parseSkillsAddCommand('$ pnpm dlx skills add https://github.com/owner/repo')).toEqual({
      source: 'https://github.com/owner/repo',
      skills: [],
    });
  });

  it('splits the owner/repo@skill shorthand', () => {
    expect(
      parseSkillsAddCommand('npx skills add vercel-labs/agent-skills@react-best-practices -g -y'),
    ).toEqual({ source: 'vercel-labs/agent-skills', skills: ['react-best-practices'] });
  });

  it('keeps @ in local paths', () => {
    expect(parseSkillsAddCommand('npx skills add ./repo@draft')).toEqual({
      source: './repo@draft',
      skills: [],
    });
  });

  it('keeps @ in SSH sources', () => {
    expect(parseSkillsAddCommand('npx skills add git@github.com:owner/repo.git')).toEqual({
      source: 'git@github.com:owner/repo.git',
      skills: [],
    });
  });

  it('keeps backslash-escaped spaces in a source', () => {
    expect(parseSkillsAddCommand('npx skills add /tmp/my\\ skill')).toEqual({
      source: '/tmp/my skill',
      skills: [],
    });
  });

  it('keeps backslashes in a Windows path', () => {
    expect(parseSkillsAddCommand('npx skills add C:\\Users\\me\\skills')).toEqual({
      source: 'C:\\Users\\me\\skills',
      skills: [],
    });
  });

  it('keeps a trailing backslash in a quoted Windows path', () => {
    expect(parseSkillsAddCommand('npx skills add "C:\\Users\\me\\my skill\\"')).toEqual({
      source: 'C:\\Users\\me\\my skill\\',
      skills: [],
    });
  });

  it('skips values of other options before the source', () => {
    expect(
      parseSkillsAddCommand(
        `npx skills add --metadata '{"origin":"docs"}' --subagent a b -g owner/repo`,
      ),
    ).toEqual({ source: 'owner/repo', skills: [] });
  });

  it('ignores values that are not a skills add command', () => {
    expect(parseSkillsAddCommand('owner/repo')).toBeNull();
  });

  it('ignores a command without a source', () => {
    expect(parseSkillsAddCommand('npx skills add --skill a')).toBeNull();
  });
});
