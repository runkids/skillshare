import { expect, it } from 'vitest';
import {
  doctorCategory,
  findingsByFile,
  groupDoctorChecks,
  matchesDoctorFilter,
  problemCount,
  skillForFile,
} from './doctorGroups';

it('groups checks of one name in arrival order under their most urgent status', () => {
  const groups = groupDoctorChecks([
    { name: 'source', status: 'pass', message: 'ok' },
    { name: 'bundled_references', status: 'warning', message: 'a.md:1: dangling-link: x' },
    { name: 'plugins', status: 'pass', message: 'ok' },
    { name: 'bundled_references', status: 'error', message: 'b.md:2: reference-escapes-root: y' },
    { name: 'plugins', status: 'pending', message: 'Checking plugins...' },
  ]);
  expect(groups.map((g) => [g.name, g.status, g.checks.length])).toEqual([
    ['source', 'pass', 1],
    ['bundled_references', 'error', 2],
    ['plugins', 'pending', 2],
  ]);
});

it('keeps only the checks a filter matches, so a check with an error and warnings shows under both', () => {
  const checks = [
    {
      name: 'bundled_references',
      status: 'error' as const,
      message: 'a.md:1: reference-escapes-root: x',
    },
    { name: 'bundled_references', status: 'warning' as const, message: 'b.md:2: dangling-link: y' },
  ];
  expect(
    groupDoctorChecks(checks, 'warning').map((g) => [g.name, g.status, g.checks.length]),
  ).toEqual([['bundled_references', 'warning', 1]]);
});

it('shows a running check under every filter and info under pass', () => {
  expect(
    ['all', 'error', 'warning', 'pass'].every((f) => matchesDoctorFilter('pending', f as never)),
  ).toBe(true);
  expect(matchesDoctorFilter('info', 'pass')).toBe(true);
  expect(matchesDoctorFilter('warning', 'error')).toBe(false);
});

it('files a broken project lockfile under skills', () => {
  expect(doctorCategory('lockfile')).toBe('skills');
});

it('files a check the dashboard does not know under other, and agent targets under targets', () => {
  expect([doctorCategory('agent_target_claude'), doctorCategory('new_check')]).toEqual([
    'targets',
    'other',
  ]);
});

it('splits findings by file and keeps checks that are not findings', () => {
  const { files, others } = findingsByFile([
    {
      name: 'r',
      status: 'warning',
      message: 'web/guides/a.md:47: dangling-link: broken local link: "./app.js" not found',
      details: ['import("./app.js")'],
    },
    { name: 'r', status: 'warning', message: 'tools: references could not be checked' },
    {
      name: 'r',
      status: 'error',
      message: 'web/guides/a.md:52: reference-escapes-root: outside the skill',
    },
  ]);
  expect(files).toEqual([
    {
      path: 'web/guides/a.md',
      findings: [
        {
          line: 47,
          rule: 'dangling-link',
          text: 'broken local link: "./app.js" not found',
          status: 'warning',
          snippet: 'import("./app.js")',
        },
        { line: 52, rule: 'reference-escapes-root', text: 'outside the skill', status: 'error' },
      ],
    },
  ]);
  expect(others.map((c) => c.message)).toEqual(['tools: references could not be checked']);
});

it('finds the skill a reported file belongs to by its deepest folder', () => {
  const skills = [{ relPath: 'frontend' }, { relPath: 'frontend/improve-react' }];
  expect([
    skillForFile('frontend/improve-react/AUDIT.md', skills)?.relPath,
    skillForFile('frontend-extra/SKILL.md', skills),
  ]).toEqual(['frontend/improve-react', undefined]);
});

it('counts only the problems in a check, so passing targets beside a failing one are left out', () => {
  const [group] = groupDoctorChecks([
    { name: 'targets', status: 'pass', message: 'claude: ok' },
    { name: 'targets', status: 'warning', message: 'cursor: drift' },
    { name: 'targets', status: 'pass', message: 'codex: ok' },
  ]);
  expect(problemCount(group)).toBe(1);
});
