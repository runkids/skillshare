import { describe, expect, it } from 'vitest';
import { sceneFor } from './hookScenes';

describe('sceneFor', () => {
  it.each([
    [['start'], 'resume'],
    [['end'], 'resume'],
    [['send'], 'title'],
    [['stop'], 'dark'],
    [['compact'], 'translate'],
    [[], 'fix'],
    [['start', 'stop'], 'fix'],
  ])('follows the moment picked: %j', (taken, id) => {
    expect(sceneFor(taken, []).id).toBe(id);
  });

  it('pushes only when commands are the one tool picked', () => {
    expect(sceneFor(['post'], ['run']).id).toBe('push');
    expect(sceneFor(['pre'], ['edit', 'run']).id).toBe('fix');
  });

  it('shows a blocked push only for the ready-made guard, before the command', () => {
    expect(sceneFor(['pre'], ['run'], true).id).toBe('blocked');
    expect(sceneFor(['post'], ['run'], true).id).toBe('push');
    expect(sceneFor(['pre'], ['run'], false).id).toBe('push');
  });

  it('uses every tool in every conversation', () => {
    for (const s of [sceneFor([], []), sceneFor(['start'], []), sceneFor(['pre'], ['run'])])
      expect(s.tools.map(([tool]) => tool)).toEqual(['read', 'edit', 'run']);
  });
});
