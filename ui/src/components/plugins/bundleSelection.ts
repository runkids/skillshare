import type {
  Bundle,
  BundleItem,
  BundlePluginInfo,
  BundleRequest,
  BundleSelection,
} from '../../api/bundles';

/** What happens to items the plugin adds later: left out (an include list) or taken (an exclude list). */
export type NewMode = 'include' | 'exclude';

export interface BundleDraft {
  /** Skills ticked. A name that is taken stays here but is never picked. */
  skills: string[];
  skillMode: NewMode;
  mcps: string[];
  mcpMode: NewMode;
  /** The Agents the servers sync to; null follows the MCP defaults and leaves mcp.targets out. */
  targets: string[] | null;
  /** Empty means the plugin's own name. */
  name: string;
  into: string;
}

/** The folder as the server joins it: no empty or `.` segments, so `a//b/` and `a/./b` are `a/b`. */
export const cleanInto = (into: string) =>
  into
    .trim()
    .replace(/\\/g, '/')
    .split('/')
    .filter((seg) => seg && seg !== '.')
    .join('/');

/** Where a skill lands in the skills source. */
export const skillPath = (into: string, name: string) => {
  const folder = cleanInto(into);
  return folder ? `${folder}/${name}` : name;
};

/** The name the bundle is saved under, and that owns what it adds. */
export const effectiveName = (draft: Pick<BundleDraft, 'name'>, plugin: BundlePluginInfo) =>
  draft.name.trim() || plugin.name;

/** Skills whose destination is held by a skill this bundle does not own. */
export function takenSkills(
  plugin: BundlePluginInfo,
  into: string,
  skills: { relPath: string; bundle?: string }[],
  owner: string,
) {
  const held = new Set(skills.filter((s) => s.bundle !== owner).map((s) => s.relPath));
  return new Set(plugin.skills.filter((s) => held.has(skillPath(into, s.name))).map((s) => s.name));
}

/** Servers whose name is already in mcp.servers and not put there by this bundle. */
export function takenServers(plugin: BundlePluginInfo, existing: string[], own: string[]) {
  const held = new Set(existing.filter((name) => !own.includes(name)));
  return new Set(plugin.mcpServers.filter((m) => held.has(m.name)).map((m) => m.name));
}

const pick = (names: string[], on: string[], taken: Set<string>) =>
  names.filter((name) => on.includes(name) && !taken.has(name));

/** The skills and servers that will be added: ticked, and not taken. */
export function picked(
  plugin: BundlePluginInfo,
  draft: BundleDraft,
  takenSkill: Set<string>,
  takenServer: Set<string>,
) {
  return {
    skills: pick(
      plugin.skills.map((s) => s.name),
      draft.skills,
      takenSkill,
    ),
    mcps: pick(
      plugin.mcpServers.map((m) => m.name),
      draft.mcps,
      takenServer,
    ),
  };
}

/** A fresh add takes everything the plugin has; new upstream items are left out until asked for. */
/** Whether two bundle declarations save the same thing; the order of keys and lists does not count. */
export function sameDeclaration(a: Bundle, b: Bundle): boolean {
  const norm = (x: Bundle) =>
    JSON.stringify(x, (_key, v: unknown) =>
      Array.isArray(v)
        ? [...v].sort((x, y) => String(x).localeCompare(String(y)))
        : v && typeof v === 'object'
          ? Object.fromEntries(Object.entries(v).sort(([k1], [k2]) => k1.localeCompare(k2)))
          : v,
    );
  return norm(a) === norm(b);
}

export function initialDraft(plugin: BundlePluginInfo): BundleDraft {
  return {
    skills: plugin.skills.map((s) => s.name),
    skillMode: 'include',
    mcps: plugin.mcpServers.map((m) => m.name),
    mcpMode: 'include',
    targets: null,
    name: '',
    into: '',
  };
}

function ticked(selection: BundleSelection | undefined, names: string[]) {
  // As the server reads it: an exclude list, even `[]`, takes the rest; neither list takes nothing.
  if (selection?.exclude) {
    const { exclude } = selection;
    return { mode: 'exclude' as const, on: names.filter((n) => !exclude.includes(n)) };
  }
  const include = selection?.include ?? [];
  return { mode: 'include' as const, on: names.filter((n) => include.includes(n)) };
}

/** The dialog for a bundle that exists: its selection, folder, Agents and locked name. */
export function draftFromBundle(plugin: BundlePluginInfo, bundle: Bundle): BundleDraft {
  const skills = ticked(
    bundle.skills,
    plugin.skills.map((s) => s.name),
  );
  const mcps = ticked(
    bundle.mcp,
    plugin.mcpServers.map((m) => m.name),
  );
  return {
    skills: skills.on,
    skillMode: skills.mode,
    mcps: mcps.on,
    mcpMode: mcps.mode,
    targets: bundle.mcp?.targets ?? null,
    name: bundle.name,
    into: bundle.into ?? '',
  };
}

function selectionOf(mode: NewMode, all: string[], chosen: string[]): BundleSelection | undefined {
  if (all.length === 0) return undefined;
  if (mode === 'include') return chosen.length > 0 ? { include: chosen } : undefined;
  return { exclude: all.filter((name) => !chosen.includes(name)) };
}

/** The unpack request: taken names are never sent, and in exclude mode they are excluded. */
export function buildRequest(
  base: { source: string; sourceRef?: string },
  plugin: BundlePluginInfo,
  draft: BundleDraft,
  takenSkill: Set<string>,
  takenServer: Set<string>,
): BundleRequest {
  const chosen = picked(plugin, draft, takenSkill, takenServer);
  const skills = selectionOf(
    draft.skillMode,
    plugin.skills.map((s) => s.name),
    chosen.skills,
  );
  const servers = selectionOf(
    draft.mcpMode,
    plugin.mcpServers.map((m) => m.name),
    chosen.mcps,
  );
  return {
    source: base.source,
    sourceRef: base.sourceRef || undefined,
    plugin: plugin.name,
    name: draft.name.trim() || undefined,
    into: cleanInto(draft.into) || undefined,
    skills,
    mcp: servers && { ...servers, ...(draft.targets && { targets: draft.targets }) },
  };
}

/** Selected skills that mention a server which is not selected, by server. A guess from the skills' text. */
export function mentions(plugin: BundlePluginInfo, chosen: { skills: string[]; mcps: string[] }) {
  const servers = new Set(plugin.mcpServers.map((m) => m.name));
  const found = new Map<string, string[]>();
  for (const skill of plugin.skills) {
    if (!chosen.skills.includes(skill.name)) continue;
    for (const server of skill.mentions ?? []) {
      if (!servers.has(server) || chosen.mcps.includes(server)) continue;
      found.set(server, [...(found.get(server) ?? []), skill.name]);
    }
  }
  return [...found].map(([server, skills]) => ({ server, skills }));
}

/** The draft without the skills the audit stopped, which it names by destination path. */
export function leaveOut(plugin: BundlePluginInfo, draft: BundleDraft, items: BundleItem[]) {
  const stopped = new Set(
    items.filter((i) => i.kind === 'skill' && i.action === 'blocked').map((i) => i.name),
  );
  const names = plugin.skills
    .filter((s) => stopped.has(skillPath(draft.into, s.name)))
    .map((s) => s.name);
  return { ...draft, skills: draft.skills.filter((name) => !names.includes(name)) };
}

/** Which name the server refused, for its "already exists … not owned by bundle" failure. */
export function takenFailure(text: string) {
  const skill = text.match(/^skill "(.+?)" already exists in .* is not owned by bundle/);
  if (skill) return { kind: 'skill' as const, name: skill[1] };
  const server = text.match(/^MCP server "(.+?)" already exists in .* is not owned by bundle/);
  return server ? { kind: 'mcp' as const, name: server[1] } : null;
}
