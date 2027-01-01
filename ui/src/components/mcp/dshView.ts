import type { DSHGroup } from '../../api/mcp';

/** A list this long gets a search field. */
export const DSH_SEARCH_FROM = 9;

/** The groups with a server whose name holds `query`. A file that could not be used stays: the name may be in it. */
export function findDSH(groups: DSHGroup[], query: string): DSHGroup[] {
  const text = query.trim().toLowerCase();
  return groups
    .map((group) => ({
      ...group,
      servers: group.servers.filter((server) => server.name.toLowerCase().includes(text)),
    }))
    .filter((group) => group.problem || group.servers.length > 0);
}

/** The sentence for a file that could not be used. The shared one can also turn a profile's servers off. */
export function dshProblemKey({ problem, profile }: DSHGroup): string {
  return `mcp.dsh.${problem}${profile ? '' : 'Shared'}`;
}
