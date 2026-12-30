import { describe, expect, it } from 'vitest';
import type { useT } from '../i18n';
import { explainInstallStop, joinItemErrors, stoppedItemMessage } from './batchStop';

const t = ((key: string, vars?: Record<string, unknown>) =>
  vars ? `${key} ${JSON.stringify(vars)}` : key) as ReturnType<typeof useT>;
const save = 'failed to save install metadata: disk full';

describe('explainInstallStop', () => {
  it('counts what a closing server left out', () => {
    const left = ['a', 'b'].map((name) => ({
      name,
      error: 'not attempted: skillshare is shutting down',
    }));
    expect(explainInstallStop(left, t)).toEqual({
      message: 'install.stop.closing.other {"count":2}',
      others: [],
    });
  });

  it('gives the reason of a failed save once and names the items without a record', () => {
    const { message, others } = explainInstallStop(
      [
        { name: 'x', error: 'no SKILL.md' },
        ...['a', 'b', 'c', 'd', 'e', 'f'].map((name) => ({ name, error: save })),
        { name: 'g', error: `not attempted: ${save}` },
      ],
      t,
    );
    expect(others).toEqual([{ name: 'x', error: 'no SKILL.md' }]);
    expect(message?.split('\n')).toEqual([
      'install.stop.left.one {"count":1}',
      'install.stop.unsaved {"names":"a, b, c, d, e +1","force":"install.url.force"}',
      'install.stop.reason {"detail":"disk full"}',
    ]);
  });
});

describe('joinItemErrors', () => {
  it('gives a shared reason once', () => {
    const errors = [
      { name: 'a', error: 'disk full' },
      { name: 'x', error: 'no SKILL.md' },
      { name: 'b', error: 'disk full' },
    ];
    expect(joinItemErrors(errors)).toBe('a, b: disk full; x: no SKILL.md');
  });
});

describe('stoppedItemMessage', () => {
  it.each([
    ['not attempted: skillshare is shutting down', 'update.stop.closing'],
    [`not attempted: ${save}`, 'update.stop.saveFailed {"detail":"disk full"}'],
    [save, 'update.stop.unsaved {"detail":"disk full"}'],
    ['no SKILL.md', 'no SKILL.md'],
  ])('%s', (message, shown) => {
    expect(stoppedItemMessage(message, t)).toBe(shown);
  });
});
