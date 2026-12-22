import { describe, expect, it } from 'vitest';
import type { MCPToolCostServer } from '../../api/mcpCheck';
import type { AnalyzeSkill } from '../../api/types/diagnostics';
import {
  nextCostSort,
  shownAnalysis,
  sortMCPServers,
  sortSkillCosts,
  type MCPServerSort,
  type SkillCostSort,
} from './contextCost';

describe('nextCostSort', () => {
  it('starts a different column in its configured direction and toggles the active column', () => {
    const initial: MCPServerSort = { column: 'tokens', direction: 'descending' };
    const selected = nextCostSort(initial, 'tools', 'ascending');
    expect(selected).toEqual({ column: 'tools', direction: 'ascending' });
    const reversed = nextCostSort(selected, 'tools', 'ascending');
    expect(reversed).toEqual({ column: 'tools', direction: 'descending' });
    expect(nextCostSort(reversed, 'tools', 'ascending')).toEqual(selected);
  });

  it('can start a new column with the highest counts first', () => {
    const initial: SkillCostSort = { column: 'onDemand', direction: 'ascending' };
    expect(nextCostSort(initial, 'usage', 'descending')).toEqual({
      column: 'usage',
      direction: 'descending',
    });
  });
});

const checked = '2026-01-01T00:00:00Z';
const servers: MCPToolCostServer[] = [
  { name: 'server-10', tools: 2, tokens: 10_200, checked },
  { name: 'server-2', tools: 12, tokens: 1_250, checked },
  { name: 'alpha', tools: 0, tokens: 0 },
  { name: 'empty', tools: 0, tokens: 0, checked },
];

const cases: [MCPServerSort['column'], MCPServerSort['direction'], string[]][] = [
  ['server', 'ascending', ['alpha', 'empty', 'server-2', 'server-10']],
  ['server', 'descending', ['server-10', 'server-2', 'empty', 'alpha']],
  ['tools', 'ascending', ['empty', 'server-10', 'server-2', 'alpha']],
  ['tools', 'descending', ['server-2', 'server-10', 'empty', 'alpha']],
  ['tokens', 'ascending', ['empty', 'server-2', 'server-10', 'alpha']],
  ['tokens', 'descending', ['server-10', 'server-2', 'empty', 'alpha']],
];

describe('sortMCPServers', () => {
  it.each(cases)('sorts by %s %s without changing the cached list', (column, direction, names) => {
    expect(sortMCPServers(servers, { column, direction }).map((s) => s.name)).toEqual(names);
    expect(servers.map((s) => s.name)).toEqual(['server-10', 'server-2', 'alpha', 'empty']);
  });
});

function skill(name: string, tokens: number, count?: number): AnalyzeSkill {
  return {
    name,
    body_tokens: tokens,
    body_chars: tokens * 4,
    description_chars: 24,
    description_tokens: 6,
    path: name,
    is_tracked: false,
    usage: count === undefined ? undefined : { count },
  };
}

const skills = [
  skill('unknown', 600),
  skill('often', 200, 12),
  skill('unused', 300, 0),
  skill('rarely', 400, 2),
];
const skillCases: [SkillCostSort['column'], SkillCostSort['direction'], string[]][] = [
  ['usage', 'ascending', ['unused', 'rarely', 'often', 'unknown']],
  ['usage', 'descending', ['often', 'rarely', 'unused', 'unknown']],
  ['onDemand', 'ascending', ['often', 'unused', 'rarely', 'unknown']],
  ['onDemand', 'descending', ['unknown', 'rarely', 'unused', 'often']],
];

describe('sortSkillCosts', () => {
  it.each(skillCases)('sorts skills by %s %s', (column, direction, names) => {
    expect(sortSkillCosts(skills, { column, direction }).map((s) => s.name)).toEqual(names);
  });
});

describe('shownAnalysis', () => {
  const full = (data?: string, dataUpdatedAt = 0, isFetching = false, isError = false) => ({
    data,
    dataUpdatedAt,
    isFetching,
    isError,
  });
  const quick = (dataUpdatedAt: number) => ({ data: 'quick', dataUpdatedAt });

  it.each([
    ['the quick answer until the first full one', full(undefined, 0, true), quick(1), 'quick'],
    [
      'a newer quick answer while the full one is refreshed',
      full('full', 1, true),
      quick(2),
      'quick',
    ],
    ['the full answer until the quick one catches up', full('full', 2, true), quick(1), 'full'],
    [
      'the full answer once it is in, even when the quick one came last',
      full('full', 1),
      quick(2),
      'full',
    ],
    [
      'the quick answer when the full one failed',
      full(undefined, 0, false, true),
      quick(1),
      'quick',
    ],
    ['a newer quick answer when a refresh failed', full('full', 1, false, true), quick(2), 'quick'],
  ])('shows %s', (_, fullAnswer, quickAnswer, shown) => {
    expect(shownAnalysis(fullAnswer, quickAnswer)).toBe(shown);
  });
});
