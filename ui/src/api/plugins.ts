import { http } from './http';
import { BASE, createSSEStream, parseApiErrorPayload } from './http';

export type PluginTarget = string;
/** `npm`: the target installs npm:<package> sources (Pi, or a Pi account that runs pi). */
export interface PluginTargetDefinition {
  target: string;
  label: string;
  project: boolean;
  operations: string[];
  reason?: string;
  reasonKey?: string;
  npm?: boolean;
  /** The Agent an account is another config directory of; a built-in target is its own. */
  agent?: string;
}
/** Whether a target is Oh My Pi or one of its accounts, which installs Skillshare's npm copy. */
export const ompTarget = (definitions: PluginTargetDefinition[] = [], target: string) =>
  (definitions.find((d) => d.target === target)?.agent ?? target) === 'omp';
/** The Agent a Pi package is shared to: Oh My Pi when only Oh My Pi targets have it, else Pi. */
export const shareAgent = (definitions: PluginTargetDefinition[] = [], targets: string[]) =>
  targets.length > 0 && targets.every((t) => ompTarget(definitions, t)) ? 'omp' : 'pi';
export const targetMap = (definitions: PluginTargetDefinition[] = []) =>
  Object.fromEntries(definitions.map((d) => [d.target, d]));
export type PluginAction =
  | 'add'
  | 'import'
  | 'unimport'
  | 'manage'
  | 'sync'
  | 'check'
  | 'update'
  | 'remove'
  | 'enable'
  | 'disable';
export interface PluginRequest {
  action: PluginAction;
  /** Add the mod's panel to Herdr's layout when Herdr is open; otherwise install the files only. */
  herdrAuto?: boolean;
  name?: string;
  source?: string;
  sourceRef?: string;
  entry?: string;
  plugin?: string;
  plugins?: string[];
  /** Several packages at once, for remove, enable or disable. */
  names?: string[];
  targets?: PluginTarget[];
  from?: PluginTarget;
  /** Record an import's native ID in shared config, so other machines install it natively. */
  share?: boolean;
  /** Let sync install a declared native ID, which comes from the Agent's own marketplace. */
  acceptNative?: boolean;
  /** With enable or disable: save the selection for this machine only, not in shared config. */
  machineLocal?: boolean;
}
/** The Agents whose imports can be shared as a native ID. */
export const nativeShareTarget = (definitions: PluginTargetDefinition[] = [], target: string) =>
  ['claude', 'codex'].includes(definitions.find((d) => d.target === target)?.agent ?? target);
export interface PluginBinding {
  refChanged?: boolean;
  imported?: boolean;
  /** The native ID shared config asks this target to install from the Agent's marketplace. */
  native?: string;
  importRetained?: boolean;
  cleanup?: boolean;
  contextChanged?: boolean;
  herdrPanelMissing?: boolean;
  piRegistration?: string;
  id: string;
  source?: string;
  sourceRef?: string;
  commit?: string;
  entry?: string;
  plugin?: string;
  digest?: string;
  version?: string;
  pending?: string;
  sync?: boolean;
  /** This machine selects on its own; `sync` is then this machine's value. */
  machineLocal?: boolean;
  /** What shared config selects; sent only with `machineLocal`. Otherwise it is `sync !== false`. */
  sharedSync?: boolean;
  components?: string[];
}
export interface NativePlugin {
  id: string;
  version?: string;
  enabled: boolean;
  enabledKnown?: boolean;
  scope?: string;
  filtered?: boolean;
  importable?: boolean;
}
export interface PluginPackage {
  version?: string;
  source?: string;
  sourceRef?: string;
  plugin?: string;
  entry?: string;
  bindings: Partial<Record<PluginTarget, PluginBinding>>;
}
export interface PluginInventory {
  /** The config file that holds `plugins:`, for the page's link to it. */
  configPath?: string;
  targetDefinitions?: PluginTargetDefinition[];
  /** `source` and the rest are set when the plugin was added, so it stays managed with no Agent bound. */
  packages: Record<string, PluginPackage>;
  /** `status`: 'ready' | 'missing' (its CLI is not on PATH here) | 'blocked' (deal with it in the Agent). */
  /** `managedMarketplaces`: the Claude/Codex marketplaces Skillshare registered from its own state directory. */
  hosts: {
    target: PluginTarget;
    version: string;
    status: string;
    error?: string;
    errorKey?: string;
    errorArgs?: Record<string, string>;
    note?: string;
    noteKey?: string;
    noteArgs?: Record<string, string>;
    installed: NativePlugin[];
    managedMarketplaces?: string[];
  }[];
}
/**
 * What Sync would do to one binding, '' when nothing. Without `host` (the Agents have not
 * answered yet) only what config recorded is known.
 * ponytail: mirrors the sync case of Service.Preview in internal/plugin/service.go; return
 * the plan from the API instead if the two ever drift.
 */
export const syncAction = (b: PluginBinding, host?: PluginInventory['hosts'][number]) => {
  if (b.contextChanged) return '';
  if (b.imported && !b.id) {
    // A declared native ID: sync installs it from the Agent's marketplace, or records one already there.
    if (!b.native || b.sync === false || !host || host.error || host.status !== 'ready') return '';
    return host.installed.some((i) => i.id === b.native) ? 'import' : 'install';
  }
  const exists = host?.installed.some((i) => i.id === b.id);
  // The plugin is gone but the marketplace Skillshare registered for it is still there.
  const leftover =
    !exists &&
    !!b.source &&
    b.id.includes('@') &&
    !!host?.managedMarketplaces?.includes(b.id.slice(b.id.indexOf('@') + 1));
  if (b.cleanup) return host && !host.error ? 'remove' : '';
  if (b.sync === false) return exists || leftover ? 'uninstall' : '';
  if (b.refChanged && host?.status === 'ready' && !host.error) return exists ? 'update' : 'install';
  if (b.pending) return b.pending === 'install' && exists && !b.piRegistration ? '' : b.pending;
  return !host || host.error || exists ? '' : 'install';
};
/** What shared config selects for a binding, which this machine may override. */
export const sharedSelected = (b: PluginBinding) =>
  b.machineLocal ? b.sharedSync !== false : b.sync !== false;
/** Local binding state shown beside the existing target checkbox. */
export const bindingStatus = (b: PluginBinding, host?: PluginInventory['hosts'][number]) => {
  if (b.contextChanged) return 'plugins.accountChanged';
  if (b.cleanup) return 'plugins.cleanup';
  if (b.imported && !b.id) return b.native ? 'plugins.nativeRequired' : 'plugins.importRequired';
  if (syncAction(b, host)) return 'plugins.pending';
  if (b.importRetained) return 'plugins.importRetained';
  if (!host) return '';
  if (host.error) return 'plugins.unverified';
  const installed = host.installed.find((i) => i.id === b.id);
  return installed && installed.enabledKnown !== false && !installed.enabled
    ? 'plugins.nativeDisabled'
    : '';
};
/**
 * A binding's version: what config recorded, else what the Agent reports installed. On a Pi
 * target, and for any import, the Agent's answer comes first: Pi reads each installed package's
 * package.json, npm, git or local, and an Agent updates an import from its own marketplace, so a
 * version recorded at import goes stale.
 */
export const bindingVersion = (
  inventory: Pick<PluginInventory, 'hosts' | 'targetDefinitions'>,
  target: PluginTarget,
  b: PluginBinding,
) => {
  const installed = inventory.hosts
    .find((h) => h.target === target)
    ?.installed.find((i) => i.id === b.id)?.version;
  const pi =
    !ompTarget(inventory.targetDefinitions, target) &&
    inventory.targetDefinitions?.some((d) => d.target === target && d.npm);
  return pi || !b.source ? (installed ?? b.version) : (b.version ?? installed);
};
/**
 * The Agents where a plugin is an import that Skillshare could install from the plugin's source
 * instead. An npm package already updates through npm, and a target sync skips would be removed
 * again by the next sync.
 */
export const manageableTargets = (inventory: Pick<PluginInventory, 'packages'>, name: string) => {
  const pkg = inventory.packages[name];
  if (!pkg?.source || pkg.source.startsWith('npm:')) return [];
  return Object.entries(pkg.bindings)
    .filter(([, b]) => b?.imported && b.id && b.sync !== false)
    .map(([target]) => target);
};
/**
 * The command that adds this plugin from its source on another machine, '' when the source is a
 * local directory, which only exists here. Agents are left for whoever runs it to choose. It always
 * adds globally: run inside a project with its own config, it would otherwise land in that project.
 */
const quote = (s: string) => (/^[\w@%+=:,./-]+$/.test(s) ? s : `'${s.replace(/'/g, `'"'"'`)}'`);
export const pluginShareCommand = (
  name: string,
  p: { source?: string; sourceRef?: string; plugin?: string; entry?: string },
) => {
  if (!p.source?.startsWith('https://')) return '';
  const flags: [string, string | undefined][] = [
    ['--plugin', p.plugin],
    ['--name', p.plugin && p.plugin !== name ? name : undefined],
    ['--source-ref', p.sourceRef],
    ['--entry', p.entry],
  ];
  return [
    'skillshare plugin add',
    quote(p.source),
    ...flags.filter(([, v]) => v).map(([flag, v]) => `${flag} ${quote(v!)}`),
    '-g',
  ].join(' ');
};
/** The name an npm source is recorded under when none is given, as the server derives it (npmSpec): the package name without its version or @scope. */
export function npmDefaultName(source: string) {
  const spec = source.slice('npm:'.length).trim();
  const at = spec.indexOf('@', 1);
  const name = at > 0 ? spec.slice(0, at) : spec;
  return name.slice(name.lastIndexOf('/') + 1);
}
/**
 * Whether Oh My Pi can install an npm source, as the server decides (ompNpmSource): a bare name,
 * for npm's latest, or an exact version. A range or tag could change after the review.
 */
export function ompNpmSource(source: string) {
  const spec = source.slice('npm:'.length).trim();
  const at = spec.indexOf('@', 1);
  return at < 0 || /^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(spec.slice(at + 1));
}
/**
 * The command that installs an npm package on another machine, '' for a package Pi has from Git or
 * a local path. An npm add needs a Pi or Oh My Pi target: `ask` leaves it to the prompt, otherwise
 * `target` is named, the built-in one, since the sharer's own may be an account of theirs.
 */
export const piShareCommand = (name: string, id: string, ask: boolean, target = 'pi') => {
  if (!/^npm:\S+$/.test(id)) return '';
  const named = npmDefaultName(id) === name ? [] : [`--name ${quote(name)}`];
  return [
    'skillshare plugin add',
    quote(id),
    ...named,
    ...(ask ? [] : [`--target ${target}`]),
    '-g',
  ].join(' ');
};
export interface PluginCandidate {
  herdrPanel?: boolean;
  name: string;
  description: string;
  version: string;
  targets: PluginTarget[];
  components: string[];
  problem?: string;
  problemKey?: string;
  problemArgs?: Record<string, string>;
  targetInfo?: Record<
    string,
    {
      manifest: string;
      gitSubdir?: { repo: string; path: string; ref: string };
      path?: string;
      version?: string;
      logo?: string;
      entry?: string;
      herdrDock?: { place: string; size?: number };
      components: string[];
      problem?: string;
      problemKey?: string;
      problemArgs?: Record<string, string>;
    }
  >;
}
export type PluginCopyReason =
  | 'in-use'
  | 'referenced'
  | 'omp'
  | 'installed'
  | 'unreadable'
  | 'unfinished'
  | 'changed';

export interface PluginCopy {
  name: string;
  path: string;
  plugin?: string;
  source?: string;
  bytes: number;
  reason?: PluginCopyReason;
  /** The file or tool the reason is about. */
  detail?: string;
  /** The OMP target whose store keeps the copy. */
  target?: string;
  error?: string;
}

export interface PluginCopies {
  removed: PluginCopy[];
  kept: PluginCopy[];
  bytes: number;
}

export interface PluginDiscovery {
  roamSource?: string;
  warnings?: string[];
  source: string;
  sourceRef?: string;
  commit?: string;
  targetDefinitions?: PluginTargetDefinition[];
  digest: string;
  candidates: PluginCandidate[];
}
export interface PluginPlan {
  herdrPanel?: { from: string; name: string; clone?: boolean; switch?: boolean; mod?: string };
  /** Why the layout is left alone, when Herdr was asked to show the panel and could not. */
  herdrNote?: string;
  herdrNoteKey?: string;
  herdrNoteArgs?: Record<string, string>;
  revision: string;
  blocked: boolean;
  changes: {
    name: string;
    target: PluginTarget;
    id: string;
    action: string;
    failed?: boolean;
    guidance?: boolean;
    message?: string;
    messageKey?: string;
    messageArgs?: Record<string, string>;
    components?: string[];
    /** Those of `components` the installed version did not have. */
    addedComponents?: string[];
    preservedKeys?: string[];
    logo?: string;
    binding?: PluginBinding;
  }[];
}
export interface PluginOutcome {
  name: string;
  target: PluginTarget;
  status: string;
  guidance?: boolean;
  message?: string;
  messageKey?: string;
  messageArgs?: Record<string, string>;
}

export interface PluginRun {
  name: string;
  target: string;
  version?: string;
}

/** Rows that differ only by Agent become one row naming every Agent; `key` says what else must match. */
export function byPlugin<R extends PluginRun>(rows: R[], key: (r: R) => string = () => '') {
  const groups = new Map<string, R & { targets: string[] }>();
  for (const r of rows) {
    const k = `${r.name}\0${key(r)}`;
    const group = groups.get(k);
    if (group) group.targets.push(r.target);
    else groups.set(k, { ...r, targets: [r.target] });
  }
  return [...groups.values()];
}
export interface PluginResult {
  result: { results: PluginOutcome[] } | null;
  failure: string;
}
/** What a check showed for one Agent of a plugin: the version an update would bring, and the source it came from. */
export interface PluginUpdate {
  version: string;
  commit?: string;
  digest?: string;
  id?: string;
  source?: string;
  sourceRef?: string;
  plugin?: string;
  entry?: string;
  /** What the version includes and the installed one did not. Shown only; the server does not take it back. */
  addedComponents?: string[];
}
/** One plugin of a batch update, with what the check showed per Agent so a source that moved since is not installed. */
export interface PluginUpdateItem {
  name: string;
  targets: PluginTarget[];
  seen?: Record<PluginTarget, Omit<PluginUpdate, 'addedComponents'>>;
}
export type PluginUpdateEvent =
  | { event: 'start'; name: string }
  | { event: 'plan'; name: string; plan: PluginPlan }
  | {
      event: 'result';
      name: string;
      plan: PluginPlan | null;
      result: PluginResult['result'];
      failure: string;
      stale: boolean;
    }
  | { event: 'done'; failure: string };

/** One plugin's answer from the update check: its plan, or why it could not be checked. */
export interface PluginCheckEvent {
  name: string;
  plan: PluginPlan | null;
  error?: string;
  error_code?: string;
  error_params?: Record<string, string>;
}

/** Reads the server's event stream for a batch update until `done`. EventSource (createSSEStream) cannot POST the picks, so fetch reads the stream. */
async function updateStream(items: PluginUpdateItem[], on: (e: PluginUpdateEvent) => void) {
  const res = await fetch(BASE + '/plugins/update/stream', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ items }),
  });
  if (!res.ok || !res.body)
    throw new Error(
      parseApiErrorPayload(await res.json().catch(() => null), res.status, res.statusText).message,
    );
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = '';
  for (;;) {
    const { value, done } = await reader.read();
    if (done)
      throw new Error('The update stream closed before it finished; refresh to see what changed.');
    buffer += value;
    for (let end = buffer.indexOf('\n\n'); end >= 0; end = buffer.indexOf('\n\n')) {
      const block = buffer.slice(0, end);
      buffer = buffer.slice(end + 2);
      const event = /^event: (.*)$/m.exec(block)?.[1];
      const data = /^data: (.*)$/m.exec(block)?.[1];
      if (!event || data === undefined) continue;
      on({ event, ...JSON.parse(data) } as PluginUpdateEvent);
      if (event === 'done') return;
    }
  }
}

type PluginHost = PluginInventory['hosts'][number];
// A failed inventory could arrive as null; one Agent must not break the whole page.
const hostOf = (h: PluginHost): PluginHost => ({
  ...h,
  installed: (h.installed as NativePlugin[] | null) ?? [],
});
const inventoryOf = (inv: PluginInventory) => ({ ...inv, hosts: inv.hosts.map(hostOf) });

export interface RoamReview {
  version: string;
  previewID: string;
  preview: {
    source: string;
    artifact: { version?: string; commit?: string };
    warnings: string[];
    plugins: {
      name: string;
      title: string;
      description: string;
      version: string;
      requires: { name: string; state: string }[];
    }[];
  };
}

export interface RoamInventory {
  revision?: string;
  instance: string;
  version: string;
  sources: {
    source: string;
    managed: boolean;
    changes?: string[];
    state: { kind: string };
    plugins: string[];
    running?: { version?: string; commit?: string };
    listing: { layer: string; shadows?: boolean[] };
    pinned?: boolean;
    update?: { result: { kind: string; to?: { version?: string; commit?: string } } };
  }[];
  plugins: {
    name: string;
    origin: string;
    state: string;
    switch: { kind: string; on: boolean; by?: { kind: string } } | null;
  }[];
  plans: { action: string; argument: string; source: string; affected: string[] }[];
}

export const pluginsApi = {
  roamCheck: () => http.post<RoamInventory>('/plugins/pi-roam', { action: 'check' }),
  roamPreview: (source: string) =>
    http.post<RoamReview>('/plugins/pi-roam', { action: 'preview', source }),
  roamConfirm: (action: 'install' | 'cancel', previewID: string, selected?: string[]) =>
    http.post('/plugins/pi-roam', { action, previewID, selected }),
  roamChange: (action: 'import' | 'update', source: string, revision: string) =>
    http.post('/plugins/pi-roam', { action, source, revision }),
  roam: () => http.get<RoamInventory>('/plugins/pi-roam'),
  /** `hosts: false` answers from config alone, without waiting on any Agent's CLI; `hosts` comes back empty. */
  list: (hosts = true) =>
    http.get<PluginInventory>(hosts ? '/plugins' : '/plugins?hosts=false').then(inventoryOf),
  /** The full inventory, with each Agent passed to `on` as soon as it answers. */
  hosts: (on: (h: PluginHost) => void, signal?: AbortSignal) =>
    new Promise<PluginInventory>((resolve, reject) => {
      signal?.throwIfAborted();
      const stream = createSSEStream(
        BASE + '/plugins/hosts/stream',
        {
          host: (h: PluginHost) => on(hostOf(h)),
          done: (d: { inventory?: PluginInventory; failure?: string }) =>
            d.inventory ? resolve(inventoryOf(d.inventory)) : reject(new Error(d.failure)),
        },
        reject,
        'The Agents stopped answering before they all had.',
      );
      signal?.addEventListener(
        'abort',
        () => {
          stream.close();
          reject(signal.reason);
        },
        { once: true },
      );
    }),
  /** `name` is a plugin already managed here: its reviewed copy answers instead of downloading the source again. */
  discover: (
    source: string,
    sourceRef?: string,
    entry?: string,
    name?: string,
    detectRoam?: boolean,
  ) =>
    http.post<PluginDiscovery>('/plugins/discover', { source, sourceRef, entry, name, detectRoam }),
  /** The reviewed local copy of the plugin's source; empty for an imported plugin, which has none. */
  files: (name: string) =>
    http.get<{ files: string[] }>(`/plugins/${encodeURIComponent(name)}/files`),
  file: (name: string, path: string) =>
    http.get<{ content: string }>(
      `/plugins/${encodeURIComponent(name)}/files/${path.split('/').map(encodeURIComponent).join('/')}`,
    ),
  preview: (request: PluginRequest) => http.post<PluginPlan>('/plugins/preview', { request }),
  /**
   * Checks every plugin at once on the server; each plugin's answer arrives through `on` as soon as it is ready.
   * `agent` hears each Agent the check asks (done false) before any is asked, then each again once it answers.
   */
  check: (
    on: (e: PluginCheckEvent) => void,
    signal?: AbortSignal,
    agent?: (e: { target: string; done: boolean }) => void,
  ) =>
    new Promise<void>((resolve, reject) => {
      signal?.throwIfAborted();
      const stream = createSSEStream(
        BASE + '/plugins/check/stream',
        {
          plan: on,
          agent: (e: { target: string; done: boolean }) => agent?.(e),
          done: (d: { failure: string }) => (d.failure ? reject(new Error(d.failure)) : resolve()),
        },
        reject,
        'The update check stopped before it finished.',
      );
      signal?.addEventListener(
        'abort',
        () => {
          stream.close();
          reject(signal.reason);
        },
        { once: true },
      );
    }),
  /** Which plugin copies nothing uses any more, and why each other one stays. */
  copies: (signal?: AbortSignal) => http.get<PluginCopies>('/plugins/copies', signal),
  /** Moves the named copies to the trash; one that came into use since the preview stays. */
  pruneCopies: (names: string[]) =>
    http.post<{ result: PluginCopies; failure: string }>('/plugins/copies/prune', { names }),
  apply: (request: PluginRequest, revision: string) =>
    http.post<PluginResult>('/plugins/apply', { request, revision }),
  /** Updates the plugins one after another on the server; each one's progress arrives through `on`. */
  update: updateStream,
  /** The plugin under way finishes; no other starts. */
  stopUpdate: () => http.post<{ stopping: boolean }>('/plugins/update/stop', {}),
};
