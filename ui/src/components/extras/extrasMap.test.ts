import { describe, expect, it } from 'vitest';
import type { AvailableTarget, Extra, ExtraTarget } from '../../api/client';
import { extrasMap, mapHeight, mapLayout, neighbor } from './extrasMap';
import type { ExtrasMap } from './extrasMap';

const known = [
  { name: 'claude', path: '/home/me/.claude/skills' },
  { name: 'codex', path: '/home/me/.codex/skills' },
] as AvailableTarget[];
const to = (path: string, more: Partial<ExtraTarget> = {}): ExtraTarget => ({
  path,
  mode: 'merge',
  flatten: false,
  file_count: 1,
  status: 'synced',
  ...more,
});
const extra = (name: string, targets: ExtraTarget[], more: Partial<Extra> = {}): Extra => ({
  name,
  source_dir: `/home/me/extras/${name}`,
  source_type: 'default',
  file_count: 2,
  source_exists: true,
  targets,
  ...more,
});

describe('extrasMap', () => {
  it('names a target by its tool, and any other folder by where it is', () => {
    const map = extrasMap(
      [
        extra('rules', [to('/home/me/.claude/rules'), to('/home/me/notes/rules')]),
        extra('todo', [to('/home/me/todo')]),
      ],
      known,
    );
    expect(map.targets.map(({ name, target }) => [name, target])).toEqual([
      ['claude', 'claude'],
      ['~/notes', undefined],
      ['~/todo', undefined],
    ]);
  });

  it('draws two folders of one tool as one target', () => {
    const map = extrasMap(
      [
        extra('rules', [
          to('/home/me/.claude/rules'),
          to('/home/me/.claude/more', { mode: 'copy', status: 'drift' }),
        ]),
      ],
      known,
    );
    expect(map.links).toMatchObject([
      { paths: ['~/.claude/rules', '~/.claude/more'], tag: 'merge, copy', trouble: 'drift' },
    ]);
  });

  it('names where a single file is written, with its name there', () => {
    const map = extrasMap(
      [extra('memo', [to('/home/me/.claude', { as: 'NOTES.md' })], { file: 'memo.md' })],
      known,
    );
    expect(map.links[0].paths).toEqual(['~/.claude/NOTES.md']);
  });

  it("names a project's targets by their folder in it", () => {
    const own = (name: string, rel: string, file?: string) =>
      extra(`webapp@${name}`, [to(`/code/webapp/${rel}`, { rel_path: rel })], {
        project: 'webapp',
        file,
      });
    const map = extrasMap(
      [own('rules', '.claude/rules'), own('guide', 'docs/ai'), own('ignore', '.', '.ignore')],
      known,
      '/code/webapp',
    );
    expect(map.extras.map(({ name }) => name)).toEqual(['rules', 'guide', 'ignore']);
    expect(map.targets.map(({ name }) => name)).toEqual(['.claude', 'docs', 'webapp']);
    expect(map.links.map(({ paths }) => paths[0])).toEqual(['.claude/rules', 'docs/ai', '.ignore']);
  });

  it('keeps the project folder apart from a folder of the same name in it', () => {
    const own = (name: string, rel: string) =>
      extra(`webapp@${name}`, [to(`/code/webapp/${rel}`, { rel_path: rel })], {
        project: 'webapp',
      });
    const map = extrasMap([own('a', '.'), own('b', 'webapp/docs')], known, '/code/webapp');
    expect(new Set(map.targets.map(({ id }) => id)).size).toBe(2);
  });

  it('names a folder several tools share by itself, not by one of them', () => {
    const shared = ['zed', 'goose'].map((name) => ({ name, path: '/home/me/.agents/skills' }));
    const claude = ['xcode-claude', 'claude'].map((name) => ({
      name,
      path: '/home/me/.claude/skills',
    }));
    const map = extrasMap(
      [extra('rules', [to('/home/me/.agents/rules'), to('/home/me/.claude/rules')])],
      [...shared, ...claude] as AvailableTarget[],
    );
    expect(map.targets.map(({ name, target }) => [name, target])).toEqual([
      ['claude', 'claude'],
      ['~/.agents', undefined],
    ]);
  });

  it('knows a tool by its folder on Windows', () => {
    const map = extrasMap([extra('rules', [to('C:\\Users\\me\\.claude\\rules')])], [
      { name: 'claude', path: 'C:\\Users\\me\\.claude\\skills' },
    ] as AvailableTarget[]);
    expect(map.targets[0].target).toBe('claude');
  });

  it('tells a missing source from a target that needs a sync', () => {
    const map = extrasMap(
      [
        extra('old', [to('/home/me/.codex/old', { status: 'no source' })], {
          source_exists: false,
        }),
        extra('new', [to('/home/me/.codex/new', { status: 'not synced' })]),
      ],
      known,
    );
    expect(map.extras.map(({ gone }) => gone)).toEqual([true, false]);
    expect(map.links.map(({ gone, trouble }) => [gone, trouble])).toEqual([
      [true, undefined],
      [false, 'not synced'],
    ]);
  });
});

describe('neighbor', () => {
  it('stays with the picked item when the other list is opened', () => {
    const map = extrasMap(
      [extra('a', [to('/home/me/.codex/a')]), extra('b', [to('/home/me/.claude/b')])],
      known,
    );
    expect(neighbor(map, 'e:b', 'target')).toBe('t:claude');
  });
});

describe('mapLayout', () => {
  const wide = (count: number): ExtrasMap =>
    extrasMap(
      [
        extra(
          'rules',
          Array.from({ length: count }, (_, i) => to(`/home/me/.tool${i}/rules`)),
        ),
        extra('alone', []),
      ],
      known,
    );
  for (const count of [1, 3, 8, 20]) {
    it(`keeps ${count} targets apart and inside the picture`, () => {
      const map = wide(count);
      const view = mapHeight(map);
      const { depth, boxes } = mapLayout(map, 'e:rules', 886, view);
      const cards = boxes.filter((box) => !box.main).sort((a, b) => a.y - b.y);
      expect(cards).toHaveLength(count);
      cards.forEach((card, i) => {
        if (i) expect(card.y).toBeGreaterThanOrEqual(cards[i - 1].y + cards[i - 1].h + 8);
      });
      expect(cards[0].y).toBeGreaterThanOrEqual(8);
      expect(cards[count - 1].y + cards[count - 1].h).toBeLessThanOrEqual(depth - 8);
    });
  }

  it('puts extras on the left and targets on the right, whichever is picked', () => {
    const map = wide(3);
    const at = (focus: string, id: string) =>
      mapLayout(map, focus, 886, 500).boxes.find((box) => box.id === id)!.x;
    const [target] = map.targets;
    for (const focus of ['e:rules', target.id])
      expect(at(focus, 'e:rules')).toBeLessThan(at(focus, target.id));
  });

  it('puts an extra without targets in the middle', () => {
    const { boxes } = mapLayout(wide(1), 'e:alone', 886, 500);
    expect(boxes).toHaveLength(1);
    expect(boxes[0].x + boxes[0].w / 2).toBe(443);
  });
});
