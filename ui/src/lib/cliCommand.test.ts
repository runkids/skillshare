import { describe, expect, it } from 'vitest';
import { commandCLI, commandFailure, joinNames, sourceCommand } from './cliCommand';

const rex = { id: 'rex', label: 'Rex', bin: 'rex', command: 'rex skill setup', skills: ['rex'] };

describe('commandCLI', () => {
  it.each([
    ['rex skill setup --agent claude', 'Rex'],
    ['other skills add', 'other'],
    ['owner/repo', null],
    ['https://github.com/owner/repo', null],
    ['git@github.com:owner/repo.git', null],
    ['~/My Skills/demo', null],
    ['/Users/me/My Skills', null],
    ['C:\\My Skills\\demo', null],
    ['rex', null],
    ['', null],
  ])('%s', (value, label) => {
    expect(commandCLI(value, [rex])?.label ?? null).toBe(label);
  });
});

it('sets the Chinese "and" apart from Latin names', () => {
  expect(joinNames(['Orca', 'Rex', 'Rex'], 'zh-TW')).toBe('Orca 和 Rex');
});

describe('commandFailure', () => {
  const t = (key: string) => key;
  it.each([
    ['command.missing', { message: 'cliSkills.failed.missing', missing: true }],
    ['command.timeout', { message: 'cliSkills.failed.timeout\n\nits words' }],
    ['command.no_skill', { message: 'cliSkills.failed.noSkill\n\nits words' }],
    ['command.failed', { message: 'its words' }],
    ['command.not_approved', null],
    [undefined, null],
  ])('%s', (code, want) => {
    expect(commandFailure({ code, message: 'Go error', output: 'its words' }, 'Rex', t)).toEqual(
      want,
    );
  });
});

it('shows the command of a recorded source without its bookkeeping', () => {
  expect(sourceCommand('command:yaak agent install#skill=use-yaak')).toBe('yaak agent install');
  expect(sourceCommand('github.com/acme/skills')).toBeNull();
});
