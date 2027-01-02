import type { MCPToolCostGroup, MCPToolCostServer } from '../../api/mcpCheck';
import type { AnalyzeSkill } from '../../api/types/diagnostics';
import { formatNumber, isolatedPath } from '../../i18n';
import type { Locale } from '../../i18n/locales';
import { shortenHome } from '../../lib/paths';
import { targetLabel } from '../mcp/mcpView';

type Answer<T> = { data?: T; dataUpdatedAt: number };

/**
 * The analysis to show. The full one waits for the session logs, so while it is on its way,
 * or when it failed, the quick one with the last use counts stands in if it is newer.
 */
export const shownAnalysis = <T>(
  full: Answer<T> & { isFetching: boolean; isError: boolean },
  quick: Answer<T>,
) =>
  (full.isFetching || full.isError) && quick.dataUpdatedAt > full.dataUpdatedAt
    ? quick.data
    : (full.data ?? quick.data);

/** Thousands collapse to "3.4k" so the column stays one glance wide; smaller counts stay exact. */
export const kTokens = (n: number) =>
  n < 1000
    ? n.toLocaleString()
    : n >= 10000
      ? `${Math.round(n / 1000)}k`
      : `${(n / 1000).toFixed(1)}k`;

/** A skill listing size in the Agent's unit: tokens collapse like kTokens, characters stay exact. */
export const listingAmount = (n: number, unit: string, locale: Locale) =>
  unit === 'chars' ? formatNumber(n, locale) : kTokens(n);

/** A group is one MCP target in one place: `root@target` for an mcp.projects root, the target alone for the global list. */
export const groupKey = (g: Pick<MCPToolCostGroup, 'root' | 'target'>) =>
  g.root ? `${g.root}@${g.target}` : g.target;

export const groupLabel = (g: MCPToolCostGroup) =>
  g.root
    ? `${targetLabel(g.target)} · ${isolatedPath(shortenHome(g.root))}`
    : targetLabel(g.target);

export type SortDirection = 'ascending' | 'descending';
type CostSort<Column> = { column: Column; direction: SortDirection };
export type MCPServerSort = CostSort<'server' | 'tools' | 'tokens'>;
export type SkillCostSort = CostSort<'usage' | 'onDemand'>;

export function nextCostSort<Column>(
  previous: CostSort<Column>,
  column: Column,
  initialDirection: SortDirection,
): CostSort<Column> {
  const direction =
    previous.column !== column
      ? initialDirection
      : previous.direction === 'ascending'
        ? 'descending'
        : 'ascending';
  return { column, direction };
}

const compareNames = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' }).compare;

function compareCounts(a: number | undefined, b: number | undefined, factor: number) {
  // Missing counts stay last in either direction, unlike measured zeros.
  if (a === undefined) return b === undefined ? 0 : 1;
  if (b === undefined) return -1;
  return factor * (a - b);
}

export function sortMCPServers(servers: MCPToolCostServer[], { column, direction }: MCPServerSort) {
  const factor = direction === 'ascending' ? 1 : -1;
  return [...servers].sort((a, b) =>
    column === 'server'
      ? factor * compareNames(a.name, b.name)
      : compareCounts(a.checked ? a[column] : undefined, b.checked ? b[column] : undefined, factor),
  );
}

export function sortSkillCosts(skills: AnalyzeSkill[], { column, direction }: SkillCostSort) {
  const factor = direction === 'ascending' ? 1 : -1;
  return [...skills].sort((a, b) =>
    column === 'usage'
      ? compareCounts(a.usage?.count, b.usage?.count, factor)
      : factor * (a.body_tokens - b.body_tokens),
  );
}
