import type { SyncMatrixEntry, Target } from '../api/client';
import { patternMatches } from '../components/targets/targetView';

export type FilterPatch = {
  include?: string[];
  exclude?: string[];
  agent_include?: string[];
  agent_exclude?: string[];
};

/** A pattern that matches `name` alone, as sync's LiteralPattern writes it: `[`, `*`, `?` in a class. */
export const literalPattern = (name: string) => name.replace(/[[*?]/g, '[$&]');

/**
 * The target filter change that turns one resource on or off for a target.
 * Null when only editing something the user wrote can change it: a glob pattern that also
 * matches other resources, the resource's own targets field, or a symlink-mode target.
 */
export function targetFilterPatch(
  entry: SyncMatrixEntry,
  target: Target,
  kind: 'skill' | 'agent',
  flatName: string,
): FilterPatch | null {
  const agent = kind === 'agent';
  // Sync matches agent patterns without the .md extension.
  const name = agent ? flatName.replace(/\.md$/, '') : flatName;
  const include = (agent ? target.agentInclude : target.include) ?? [];
  const exclude = (agent ? target.agentExclude : target.exclude) ?? [];
  const patch = (inc: string[] | undefined, exc: string[] | undefined): FilterPatch =>
    agent ? { agent_include: inc, agent_exclude: exc } : { include: inc, exclude: exc };

  if (entry.status === 'synced') return patch(undefined, [...exclude, literalPattern(name)]);
  if (entry.status !== 'excluded' && entry.status !== 'not_included') return null;

  // The name itself, or written escaped when it holds glob characters: only those are this resource's own.
  const lit = literalPattern(name);
  const own = (p: string) => p.trim() === name || p.trim() === lit;
  const excluding = exclude.filter((p) => patternMatches(p.trim(), name));
  if (excluding.some((p) => !own(p))) return null;
  const nextExclude = excluding.length > 0 ? exclude.filter((p) => !own(p)) : undefined;
  return patch(entry.status === 'not_included' ? [...include, lit] : undefined, nextExclude);
}
