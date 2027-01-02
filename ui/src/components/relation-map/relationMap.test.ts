import { describe, expect, it, vi } from 'vitest';
import type { AvailableTarget, Extra, Skill, SyncMatrixEntry, Target } from '../../api/client';
import {
  NO_DRAFT,
  broughtBy,
  fate,
  forSource,
  groupDests,
  readsOf,
  reposOf,
  needsPreview,
  relationMap,
  spread,
  taken,
  unevenSkills,
  withPreviews,
  type Dest,
  type MapInput,
  type RelationMap,
} from './mapModel';
import {
  canToggle,
  changedAlone,
  configLines,
  countDraft,
  isDirty,
  mcpMutations,
  saveDraft,
  setMode,
  setSkills,
  splitGroup,
  targetPatch,
  toggle,
  withSharers,
} from './mapDraft';
import { doorOf } from './mapLabels';
import { MAP, besideCard, chipSpots, mapLayout } from './mapLayout';
import { destsOf, lateTargets } from './useMapSync';
import { syncMark, targetStatus } from '../sync/targetSync';
import { reachItems } from '../sync/useSyncPlan';
import type { SyncItem } from '../sync/syncView';

const target = (name: string, more: Partial<Target> = {}): Target => ({
  name,
  path: `/h/.${name}/skills`,
  mode: 'merge',
  targetNaming: 'flat',
  status: 'merged',
  linkedCount: 0,
  localCount: 0,
  include: [],
  exclude: [],
  expectedSkillCount: 0,
  missingSkillCount: 0,
  skillsEnabled: true,
  ...more,
});
const skill = (flatName: string): Skill =>
  ({ name: flatName, kind: 'skill', flatName, relPath: flatName }) as Skill;
const entry = (
  name: string,
  to: string,
  status: SyncMatrixEntry['status'] = 'synced',
  reason = '',
): SyncMatrixEntry => ({ skill: name, target: to, status, reason, kind: 'skill' });
const extra = (name: string, paths: string[], project?: string) =>
  ({ name, project, targets: paths.map((path) => ({ path, mode: 'merge' })) }) as Extra;
const known = [{ name: 'claude', path: '/h/.claude/skills' }] as AvailableTarget[];

const build = (more: Partial<MapInput> = {}): RelationMap =>
  relationMap({
    targets: [target('claude'), target('cursor')],
    matrix: [entry('pdf', 'claude'), entry('pdf', 'cursor')],
    skills: [skill('pdf')],
    extras: [],
    known,
    mcpPaths: { claude: '/h/.claude.json', cursor: '/h/.cursor/mcp.json', factory: '/h/f.json' },
    ...more,
  });
const at = (map: RelationMap, id: string): Dest => map.byId.get(id)!;
const mcp = {
  targets: ['claude', 'cursor'],
  servers: { db: { command: 'db' }, docs: { url: 'https://x', targets: ['claude'] } },
};

describe('skills a tool reads from another target’s folder', () => {
  const two = ['pdf', 'docx'].map(skill);
  const shared = (more: Partial<Target>, name = 'opencode') =>
    target(name, { skillsReadFrom: ['universal'], ...more });
  const found = (map: RelationMap, id: string, draft = NO_DRAFT) =>
    readsOf(map, [at(map, id)], draft).map((r) => [r.path, r.items.map((i) => i.key)]);
  const map = build({
    targets: [target('universal'), shared({ skillsEnabled: false })],
    skills: two,
    matrix: [entry('pdf', 'universal'), entry('docx', 'universal', 'excluded', 'docx')],
  });

  it('are what that target gets, for a tool whose own skills are off', () => {
    expect(found(map, 'opencode')).toEqual([['/h/.universal/skills', ['pdf']]]);
  });

  it('leave out what is synced to the tool itself', () => {
    const both = build({
      targets: [target('universal'), shared({})],
      skills: two,
      matrix: [
        entry('pdf', 'universal'),
        entry('docx', 'universal'),
        entry('pdf', 'opencode'),
        entry('docx', 'opencode', 'not_included'),
      ],
    });
    expect(found(both, 'opencode')).toEqual([['/h/.universal/skills', ['docx']]]);
  });

  it('go when the draft turns that target’s skills off', () => {
    expect(found(map, 'opencode', setSkills(NO_DRAFT, [at(map, 'universal')], false))).toEqual([]);
  });

  it('come when the draft turns that target’s skills on', () => {
    const off = build({
      targets: [
        target('universal', { skillsEnabled: false, mode: 'symlink' }),
        target('opencode', { skillsEnabled: false, skillsReadFromOff: ['universal'] }),
      ],
    });
    expect(found(off, 'opencode')).toEqual([]);
    const on = setSkills(NO_DRAFT, [at(off, 'universal')], true);
    expect(found(off, 'opencode', on)).toEqual([['/h/.universal/skills', ['pdf']]]);
  });

  it('are none once the draft syncs the tool into that same folder', () => {
    const same = build({
      targets: [
        target('universal'),
        shared({ skillsEnabled: false, path: '/h/.universal/skills', exclude: ['pdf'] }),
      ],
      matrix: [entry('pdf', 'universal'), entry('pdf', 'opencode', 'na')],
    });
    const on = withPreviews(same, [entry('pdf', 'opencode', 'excluded', 'pdf')]);
    expect(found(on, 'opencode', setSkills(NO_DRAFT, [at(on, 'opencode')], true))).toEqual([]);
  });

  it('come when the draft hands the shared folder from the tool to that target', () => {
    const path = '/h/.universal/skills';
    const same = build({
      targets: [
        target('universal', { skillsEnabled: false, mode: 'symlink' }),
        target('codex', { path, skillsReadFromOff: ['universal'] }),
      ],
      matrix: [entry('pdf', 'codex')],
    });
    const on = setSkills(NO_DRAFT, [at(same, 'universal')], true);
    expect(found(same, 'codex', on)).toEqual([]);
    const handed = setSkills(on, [at(same, 'codex')], false);
    expect(found(same, 'codex', handed)).toEqual([[path, ['pdf']]]);
  });

  it('come from one folder when two targets write it, named after universal', () => {
    const codex = target('codex', { path: '/h/.universal/skills' });
    const both = build({
      targets: [
        codex,
        target('universal'),
        shared({ skillsEnabled: false, skillsReadFrom: ['codex', 'universal'] }),
      ],
      matrix: [entry('pdf', 'universal'), entry('pdf', 'codex')],
    });
    const [read, ...rest] = readsOf(both, [at(both, 'opencode')], NO_DRAFT);
    expect(read.from.map((d) => d.id)).toEqual(['universal', 'codex']);
    expect(rest).toEqual([]);
  });

  it('keep a target that has some off the card of those that have none', () => {
    const off = ['a', 'b', 'c', 'd', 'e', 'f'].map((n) => target(n, { skillsEnabled: false }));
    const many = build({
      targets: [target('universal'), ...off, shared({ skillsEnabled: false })],
      matrix: [entry('pdf', 'universal')],
    });
    expect(groupDests(many).find((g) => g.id === 'opencode')?.dests).toHaveLength(1);
  });
});

describe('unevenSkills', () => {
  const names = ['shared', 'handoff', 'statusline', 'lost'];
  const gets: Record<string, string[]> = {
    universal: ['shared'],
    claude: ['shared', 'handoff', 'statusline'],
    codex: ['handoff'],
  };
  const map = build({
    targets: [
      target('universal'),
      target('claude'),
      target('codex', { skillsReadFrom: ['universal'] }),
      target('opencode', { skillsReadFrom: ['universal'], skillsEnabled: false }),
      target('cursor', { mode: 'symlink', skillsEnabled: false, skillsReadFrom: ['claude'] }),
    ],
    skills: names.map(skill),
    matrix: Object.entries(gets).flatMap(([to, has]) =>
      names.map((n) => entry(n, to, has.includes(n) ? 'synced' : 'excluded', n)),
    ),
  });
  const told = (draft = NO_DRAFT) =>
    unevenSkills(map, draft).map((u) => [u.item.key, u.only, u.who.map((d) => d.id)]);

  it('names the fewer of those that have a skill and those that do not', () => {
    expect(told()).toEqual([
      ['lost', true, []],
      ['statusline', true, ['claude', 'cursor']],
      ['handoff', false, ['opencode', 'universal']],
    ]);
  });

  it('follows the draft', () => {
    const off = toggle(NO_DRAFT, map, [at(map, 'claude')], 'skill', 'shared', false);
    expect(told(off)).toContainEqual(['shared', false, ['claude', 'cursor']]);
  });

  it('counts a project as one that has it when any of its tools does', () => {
    const web = build({
      targets: [
        target('claude'),
        target('web@claude', { project: '/w/web' }),
        target('web@cursor', { project: '/w/web' }),
      ],
      skills: [skill('pdf'), skill('tdd')],
      matrix: [
        entry('pdf', 'claude'),
        entry('pdf', 'web@claude'),
        entry('pdf', 'web@cursor', 'excluded'),
        entry('tdd', 'claude'),
        entry('tdd', 'web@claude', 'excluded'),
        entry('tdd', 'web@cursor', 'excluded'),
      ],
    });
    const rows = unevenSkills(web, NO_DRAFT);
    expect(rows.map((u) => [u.item.key, u.only, u.who.map((d) => d.id)])).toEqual([
      ['tdd', true, ['claude']],
    ]);
  });
});

describe('relationMap', () => {
  it('keeps the underscore in a local skill name', () => {
    const map = build({ skills: [skill('_draft')], matrix: [] });
    expect(map.items.skill[0].name).toBe('_draft');
  });

  it('shows an Agent that only MCP goes to, though it is no target', () => {
    const map = build({ mcp: { targets: ['vscode'], servers: { db: { command: 'db' } } } });
    expect(at(map, 'vscode').type).toBe('other');
  });

  it('finds the MCP file of a target the client names differently', () => {
    const map = build({
      targets: [target('droid')],
      mcp: { targets: ['factory'], servers: { db: { command: 'db' } } },
    });
    expect(map.dests.map((d) => d.id)).toEqual(['droid']);
    expect(fate(map, at(map, 'droid'), 'mcp', 'db', NO_DRAFT).on).toBe(true);
  });

  it('puts all tools of a project on one card, with its extras', () => {
    const map = build({
      targets: [
        target('web@claude', { project: '/w/web' }),
        target('web@cursor', { project: '/w/web' }),
      ],
      extras: [extra('web@rules', ['/w/web/.claude/rules'], 'web')],
      projects: [{ name: 'web', path: '/w/web', missing: false }],
    });
    expect(map.dests.map((d) => d.id)).toEqual(['project:/w/web']);
    expect(map.byPath.get('/w/web/.claude/rules')).toBe('project:/w/web');
  });

  it('puts a project that only has extras on the card of its folder', () => {
    const map = build({
      targets: [],
      extras: [extra('app@rules', ['/work/app/rules'], 'app')],
      // A shared and a local project may share a name when one folder is not on this machine.
      projects: [
        { name: 'app', path: '/work/app', missing: false },
        { name: 'app', path: '/gone/app', missing: true },
      ],
      mcp: {
        targets: [],
        servers: {},
        projects: { '/work/app': { targets: ['claude'], servers: { db: { command: 'db' } } } },
      },
    });
    expect(map.dests.map((d) => d.id)).toEqual(['project:/work/app']);
    expect(doorOf('extra', at(map, 'project:/work/app')).to).toBe(
      '/projects/%2Fwork%2Fapp?tab=extras',
    );
  });

  it('gives an extra in no known tool folder a card of its own', () => {
    const map = build({ extras: [extra('rules', ['/h/.claude/rules', '/h/notes'])] });
    expect([...map.placed.extra.keys()]).toEqual(['claude', 'folder:/h/notes']);
  });

  it('counts every skill as reaching a symlink-mode target', () => {
    const na = { ...entry('pdf', 'cursor', 'na') };
    na.reasonCode = 'sync_matrix.symlink_filters_not_applicable';
    const map = build({
      targets: [target('cursor', { mode: 'symlink' })],
      matrix: [na],
    });
    expect(spread(map, 'skill', 'pdf', NO_DRAFT)).toMatchObject({ to: 1, of: 1 });
  });
});

describe('groupDests', () => {
  const names = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];

  it('lets targets with the same settings share a card once there are many', () => {
    const map = build({ targets: names.map((n) => target(n)), matrix: [] });
    expect(groupDests(map).map((g) => g.dests.length)).toEqual([8]);
  });

  it('keeps a target with other filters, or with a problem, on its own card', () => {
    const map = build({
      targets: names.map((n) =>
        target(n, n === 'b' ? { exclude: ['x'] } : n === 'c' ? { status: 'broken' } : {}),
      ),
      matrix: [],
    });
    expect(groupDests(map).map((g) => g.dests.length)).toEqual([6, 1, 1]);
  });

  it('puts a target that also takes extras below those that take only skills', () => {
    const map = build({ extras: [extra('rules', ['/h/.claude/rules'])] });
    expect(groupDests(map).map((g) => g.id)).toEqual(['cursor', 'claude']);
  });
});

describe('draft', () => {
  it('is no change once a change is undone', () => {
    const map = build();
    const off = toggle(NO_DRAFT, map, [at(map, 'claude')], 'skill', 'pdf', false);
    expect(isDirty(off)).toBe(true);
    expect(isDirty(toggle(off, map, [at(map, 'claude')], 'skill', 'pdf', true))).toBe(false);
  });

  it('writes every skill switched off for one target in one exclude list', () => {
    const map = build({
      targets: [target('claude', { exclude: ['old'] })],
      matrix: [entry('a', 'claude'), entry('b', 'claude')],
      skills: [skill('a'), skill('b')],
    });
    const claude = [at(map, 'claude')];
    const draft = toggle(
      toggle(NO_DRAFT, map, claude, 'skill', 'a', false),
      map,
      claude,
      'skill',
      'b',
      false,
    );
    expect(targetPatch(map, claude[0], draft.targets.claude)).toEqual({
      exclude: ['old', 'a', 'b'],
    });
  });

  it('does not switch a skill a pattern excludes', () => {
    const map = build({
      targets: [target('claude', { exclude: ['p*'] })],
      matrix: [entry('pdf', 'claude', 'excluded', 'p*')],
    });
    expect(canToggle(map, [at(map, 'claude')], 'skill', 'pdf', NO_DRAFT)).toBe(false);
  });

  it('does not change a project from here', () => {
    const map = build({
      targets: [target('web@claude', { project: '/w/web' })],
      matrix: [entry('pdf', 'web@claude')],
    });
    expect(canToggle(map, map.dests, 'skill', 'pdf', NO_DRAFT)).toBe(false);
  });

  it('turns Skills back on when a mode is picked', () => {
    const map = build({ targets: [target('claude', { skillsEnabled: false })] });
    const claude = at(map, 'claude');
    const draft = setMode(NO_DRAFT, [claude], 'copy');
    expect(targetPatch(map, claude, draft.targets.claude)).toEqual({
      skills_enabled: true,
      mode: 'copy',
    });
    expect(needsPreview(claude, draft)).toBe(true);
  });

  it('uses the server’s answer for filters that start to count again', () => {
    const map = withPreviews(
      build({
        targets: [target('claude', { skillsEnabled: false, exclude: ['p*'] })],
        matrix: [entry('pdf', 'claude', 'na')],
      }),
      [entry('pdf', 'claude', 'excluded', 'p*')],
    );
    const claude = at(map, 'claude');
    expect(fate(map, claude, 'skill', 'pdf', setSkills(NO_DRAFT, [claude], true))).toEqual({
      on: false,
      why: 'pattern',
      detail: 'p*',
    });
  });

  it('drops what it said about one skill once the whole folder is linked again', () => {
    const map = build({ targets: [target('claude', { mode: 'symlink' })] });
    const claude = [at(map, 'claude')];
    const merged = withPreviews(map, [entry('pdf', 'claude')]);
    const off = toggle(setMode(NO_DRAFT, claude, 'merge'), merged, claude, 'skill', 'pdf', false);
    expect(isDirty(setMode(off, claude, 'symlink'))).toBe(false);
  });

  it('does not switch a skill back that was changed the same way elsewhere', () => {
    const map = build({
      targets: [target('claude', { exclude: ['pdf'] })],
      matrix: [entry('pdf', 'claude', 'excluded', 'pdf')],
    });
    expect(targetPatch(map, at(map, 'claude'), { skill: { pdf: false } })).toEqual({});
  });

  it('takes along the targets that write the same Skills folder', () => {
    const map = build({
      targets: [target('claude', { skillsSharedWith: ['cursor'] }), target('cursor')],
    });
    expect(withSharers(map, [at(map, 'claude')]).map((d) => d.id)).toEqual(['claude', 'cursor']);
  });

  it('counts one press on a shared card once', () => {
    const map = build();
    const group = { id: 'claude', dests: map.dests };
    expect(countDraft([group], setSkills(NO_DRAFT, map.dests, false))).toBe(1);
  });

  it('splits off the target that shares a folder with the one changed alone', () => {
    const map = build({
      targets: ['codex', 'gemini', 'goose', 'windsurf'].map((n) =>
        target(n, n === 'goose' ? { skillsSharedWith: ['codex'] } : {}),
      ),
    });
    const group = { id: 'codex', dests: map.dests };
    const draft = setMode(NO_DRAFT, withSharers(map, [at(map, 'goose')]), 'copy');
    const alone = changedAlone([group], new Set(), NO_DRAFT, draft);
    expect(splitGroup(group, alone, draft).apart.map((d) => d.id)).toEqual(['codex', 'goose']);
  });

  it('splits off only a target whose changes differ from the rest of its card', () => {
    const map = build();
    const group = { id: 'claude', dests: map.dests };
    const alone = new Set(['cursor']);
    const one = setSkills(NO_DRAFT, [at(map, 'cursor')], false);
    expect(splitGroup(group, alone, one).apart.map((d) => d.id)).toEqual(['cursor']);
    expect(splitGroup(group, alone, setSkills(one, [at(map, 'claude')], false)).apart).toEqual([]);
  });
});

describe('MCP draft', () => {
  it('does not count an entry that turns the server off as a connection', () => {
    const map = build({
      mcp: { targets: ['claude'], servers: { db: { command: 'db', disabled: true } } },
    });
    expect(fate(map, at(map, 'claude'), 'mcp', 'db', NO_DRAFT).on).toBe(false);
  });

  it('names the Agents once the server no longer follows the defaults', () => {
    const map = build({ mcp });
    const draft = toggle(NO_DRAFT, map, [at(map, 'cursor')], 'mcp', 'db', false);
    expect(mcpMutations(map, draft)).toEqual([
      { name: 'db', server: { command: 'db', targets: ['claude'] }, replace: true },
    ]);
    expect(configLines(map, draft)).toEqual([
      { at: 'mcp › servers › db', was: '', now: 'targets: [claude]' },
    ]);
  });

  it('does not offer a server that loads only in projects', () => {
    const map = build({ mcp: { targets: [], servers: { db: { command: 'db', global: false } } } });
    expect(canToggle(map, [at(map, 'claude')], 'mcp', 'db', NO_DRAFT)).toBe(false);
  });
});

describe('saveDraft', () => {
  const map = build({ mcp });
  const draft = toggle(
    setSkills(NO_DRAFT, map.dests, false),
    map,
    [at(map, 'cursor')],
    'mcp',
    'docs',
    true,
  );

  it('sends one request per target and one for MCP', async () => {
    const updateTarget = vi.fn().mockResolvedValue({});
    const saveMCP = vi.fn().mockResolvedValue({});
    const { left } = await saveDraft(map, draft, { updateTarget, saveMCP });
    expect(updateTarget.mock.calls).toEqual([
      ['claude', { skills_enabled: false }],
      ['cursor', { skills_enabled: false }],
    ]);
    expect(saveMCP).toHaveBeenCalledTimes(1);
    expect(isDirty(left)).toBe(false);
  });

  it('keeps what was not saved after a refusal', async () => {
    const updateTarget = vi.fn().mockResolvedValueOnce({}).mockRejectedValueOnce(new Error('no'));
    const saveMCP = vi.fn();
    const { left, error } = await saveDraft(map, draft, { updateTarget, saveMCP });
    expect((error as Error).message).toBe('no');
    expect(Object.keys(left.targets)).toEqual(['cursor']);
    expect(left.mcp).toEqual(draft.mcp);
    expect(saveMCP).not.toHaveBeenCalled();
  });
});

describe('besideCard', () => {
  const names = Array.from({ length: 13 }, (_, i) => `t${i}`);
  const map = build({ targets: names.map((n) => target(n)), matrix: [] });
  const groups = map.dests.map((d) => ({ id: d.id, dests: [d] }));
  const rest = mapLayout(map, groups, true);

  it('puts what reaches the last card right beside it', () => {
    const { lift, middle } = besideCard(rest, 't12', ['skill'])!;
    const { kindY, kindH } = mapLayout(map, groups, true, lift);
    expect(Math.abs(kindY.skill + kindH.skill / 2 - middle)).toBeLessThanOrEqual(1);
  });

  it('leaves the library where it is for a card at the top', () => {
    expect(besideCard(rest, 't0', ['skill', 'agent', 'mcp'])!.lift).toBe(0);
  });

  it('does not change how tall the whole map is', () => {
    expect(mapLayout(map, groups, true, 800).h).toBe(rest.h);
  });
});

describe('mapLayout', () => {
  const names = ['a', 'b', 'c', 'd'];
  const map = build({ targets: names.map((n) => target(n)), matrix: [] });
  const groups = map.dests.map((d) => ({ id: d.id, dests: [d] }));
  const layout = mapLayout(map, groups, false);

  it('gives a kind with nothing in it a short row', () => {
    expect(layout.kindH.agent).toBe(MAP.kind.low);
    expect(layout.kindY.extra - layout.kindY.agent).toBe(MAP.kind.low + MAP.kind.near);
  });

  it('moves a count along its line when another is already there', () => {
    const [first, second] = layout.edges.filter((e) => e.out);
    const spots = chipSpots([first, { ...second, spots: [first.spots[0], [900, 20]] }]);
    expect(spots.get(second.id)).toEqual([900, 20]);
  });
});

describe('sync state', () => {
  const change = (part: 'target' | 'mcp', name: string, to: string, counts = true) =>
    ({
      key: name,
      row: { key: name, part: part === 'mcp' ? 'mcp' : 'skill', name, counts },
      group: { key: to, part, name: to, rows: [] },
      targets: [to],
    }) as unknown as SyncItem;

  it('names the targets the map marks, so a list of targets and the map agree', () => {
    const map = build();
    const targets = [target('claude'), target('cursor')];
    const items = [
      change('target', 'pdf', 'cursor'),
      change('mcp', 'github', 'claude'),
      change('target', 'kept', 'cursor', false),
    ];
    const late = (list: SyncItem[]) => [...lateTargets(list, targets, known)].sort();
    const marked = (list: SyncItem[]) =>
      [...new Set(list.filter((i) => i.row.counts).flatMap((i) => destsOf(map, i)))].sort();
    expect([late(items), late(items.slice(2))]).toEqual([['claude', 'cursor'], []]);
    // A row sync would not write, a conflict, still says where a part that is held back goes.
    expect([...lateTargets(items.slice(2), targets, known, {}, true)]).toEqual(['cursor']);
    expect(marked(items)).toEqual(late(items));
  });

  it('marks a target that shares the hooks file of another by that name', () => {
    const cli = [target('antigravity-cli'), target('cursor')];
    const map = build({ targets: cli, matrix: [] });
    const item = reachItems('hooks', ['antigravity'])[0];
    expect([[...lateTargets([item], cli, known, {}, true)], destsOf(map, item)]).toEqual([
      ['antigravity-cli'],
      ['antigravity-cli'],
    ]);
  });

  it('counts the project of a part that failed', () => {
    const app = [target('claude', { project: '/w/app' })];
    const [item] = reachItems('hooks', ['/w/app'], true);
    expect([...lateTargets([item], app, known, {}, true)]).toEqual(['claude']);
  });

  it('leaves alone the targets a part that failed does not write to', () => {
    const map = build();
    const targets = [target('claude'), target('cursor')];
    const failed = reachItems('hooks', ['claude']);
    expect([
      [...lateTargets(failed, targets, known, {}, true)],
      failed.flatMap((i) => destsOf(map, i)),
    ]).toEqual([['claude'], ['claude']]);
  });

  it('shows the count of skills to link when a target waits or the plan is not known yet', () => {
    expect([
      targetStatus('late', 2, true),
      targetStatus('unknown', 2, false),
      targetStatus('late', 0, true),
    ]).toEqual(['pending', 'pending', 'late']);
  });

  it('says so when a sync changes nothing and skills of the source are still not there', () => {
    expect([targetStatus('ok', 2, true), targetStatus('ok', 0, true)]).toEqual(['left', 'ok']);
  });

  it('says it cannot tell once the plan is known, and nothing before that', () => {
    expect([
      targetStatus('unknown', 0, true),
      targetStatus('unknown', 2, true),
      targetStatus('unknown', 0, false),
    ]).toEqual(['unsure', 'unsure', 'none']);
  });

  it('says a target waits whatever else is unknown, and in step only when all is known', () => {
    expect([
      syncMark(true, true, false),
      syncMark(false, true, true),
      syncMark(false, false, false),
      syncMark(false, false, true),
    ]).toEqual(['late', 'unknown', 'unknown', 'ok']);
  });
});

describe('reposOf', () => {
  it('names a repository as people do, a tracked folder and a URL alike', () => {
    const from = (flatName: string, more: Partial<Skill>): Skill => ({
      ...skill(flatName),
      ...more,
    });
    const map = build({
      skills: [
        from('a', { isInRepo: true, relPath: '_Team__kit/a', repoPath: '_Team__kit' }),
        from('b', {
          source: 'https://github.com/Team/kit',
          repoKey: 'github.com/team/kit',
          type: 'github',
        }),
        from('c', { source: 'https://github.com/Team/kit', type: 'github' }),
      ],
      matrix: [],
    });
    expect(reposOf(map)).toEqual([{ name: 'Team/kit', count: 3 }]);
  });
});

it('counts only the active source in the library, finder and target totals', () => {
  const map = build({
    skills: [
      skill('pdf'),
      skill('notes'),
      { ...skill('remote'), type: 'github', source: 'https://github.com/team/kit' },
      { ...skill('writer.md'), kind: 'agent' },
      { ...skill('editor.md'), kind: 'agent', isInRepo: true, repoPath: '_team__kit' },
    ],
    extras: [extra('rules', [])],
    matrix: [entry('pdf', 'claude'), entry('remote', 'claude')],
  });
  const local = forSource(map, 'local');
  const installed = forSource(map, 'repos');
  expect(broughtBy(map, 'local')).toBe(4);
  expect(local.items.skill.map((i) => i.key)).toEqual(['notes', 'pdf']);
  expect(local.items.agent.map((i) => i.key)).toEqual(['writer.md']);
  expect(local.items.extra).toHaveLength(1);
  expect(installed.items.skill.map((i) => i.key)).toEqual(['remote']);
  expect(installed.items.agent.map((i) => i.key)).toEqual(['editor.md']);
  expect(taken(local, map.dests[0], 'skill', NO_DRAFT).map((i) => i.key)).toEqual(['pdf']);
  expect(unevenSkills(local, NO_DRAFT).some((row) => row.item.key === 'remote')).toBe(false);
  expect(forSource(map).items.skill).toHaveLength(3);
});

it('keeps empty source categories empty and omits disabled resources', () => {
  const map = build({
    skills: [
      { ...skill('remote'), type: 'github' },
      { ...skill('writer.md'), kind: 'agent' },
      { ...skill('hidden'), disabled: true },
      { ...skill('hidden.md'), kind: 'agent', type: 'github', disabled: true },
    ],
    matrix: [],
    mcp,
  });
  expect(forSource(map, 'local').items.skill).toEqual([]);
  expect(forSource(map, 'repos').items.agent).toEqual([]);
  expect(broughtBy(map, 'local')).toBe(1);
  expect(broughtBy(map, 'repos')).toBe(1);
  expect(broughtBy(map, 'config')).toBe(2);
});

it('scopes indirect reads to the source after target filters', () => {
  const map = build({
    targets: [
      target('universal'),
      target('codex', { skillsEnabled: false, skillsReadFrom: ['universal'] }),
    ],
    skills: [skill('pdf'), { ...skill('remote'), type: 'github' }],
    matrix: [entry('pdf', 'universal'), entry('remote', 'universal', 'excluded', 'remote')],
  });
  const who = [at(map, 'codex')];
  expect(readsOf(forSource(map, 'local'), who, NO_DRAFT)[0].items).toHaveLength(1);
  expect(readsOf(forSource(map, 'repos'), who, NO_DRAFT)).toEqual([]);
});
