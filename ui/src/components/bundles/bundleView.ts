import type {
  BundleCheckResult,
  BundleItem,
  BundleListItem,
  BundleUpdateResult,
} from '../../api/bundles';

/** A commit as people read it: the first seven characters. */
const short = (commit?: string) => commit?.slice(0, 7);

/** What an update would move this bundle from and to; versions first, commits when the plugin has none. */
export function bundleChange(check?: BundleCheckResult): { from?: string; to: string } | null {
  if (!check || check.status === 'error') return null;
  if (check.latestVersion && check.latestVersion !== check.currentVersion) {
    return { from: check.currentVersion, to: check.latestVersion };
  }
  if (!check.latestVersion && check.latestCommit && check.latestCommit !== check.currentCommit) {
    return { from: short(check.currentCommit), to: short(check.latestCommit)! };
  }
  return null;
}

/**
 * Whether an update has something to bring. `modified` and `conflict` describe what the update
 * would skip, not whether it has anything to bring, so a newer version still counts there.
 */
export function updateAvailable(check?: BundleCheckResult): boolean {
  return check?.status === 'update_available' || bundleChange(check) !== null;
}

/** The skills (by path) the user edited since the unpack; an update skips them. */
export function editedSkills(check?: BundleCheckResult): Set<string> {
  return new Set(
    (check?.items ?? [])
      .filter((i) => i.kind === 'skill' && i.action === 'modified')
      .map((i) => i.name),
  );
}

/** The bundle that owns each MCP server, by server name. */
export function mcpOwners(bundles: BundleListItem[]): Map<string, string> {
  const owners = new Map<string, string>();
  for (const b of bundles) for (const name of b.installedMcps) owners.set(name, b.bundle.name);
  return owners;
}

/** What removing a bundle does, from its dry run. */
export function removalPlan(items: BundleItem[]): {
  skills: string[];
  servers: string[];
  kept: string[];
} {
  const named = (kind: BundleItem['kind'], action: BundleItem['action']) =>
    items.filter((i) => i.kind === kind && i.action === action).map((i) => i.name);
  return {
    skills: named('skill', 'remove'),
    servers: named('mcp', 'remove'),
    kept: named('skill', 'modified'),
  };
}

/** The edited skills an update left alone. */
export function skippedByUpdate(result: BundleUpdateResult): number {
  return (result.items ?? []).filter((i) => i.action === 'modified').length;
}
