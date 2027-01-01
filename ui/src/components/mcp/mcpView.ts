import { isShared, mcpOffTargets, mcpTargets } from '../../api/mcp';
import type { MCPOverride, MCPPlan, MCPProject, MCPServer, MCPToolPolicy } from '../../api/mcp';
import { plural } from '../../i18n';

export type MCPChange = MCPPlan['changes'][number];

export interface MatrixRow {
  name: string;
  /** Undefined when the entry was removed from the source but is still in Agent files. */
  server?: MCPServer;
  cells: Record<string, MCPChange>;
}

export const statusVariant: Record<string, 'default' | 'success' | 'warning' | 'danger' | 'info'> =
  {
    add: 'info',
    adopt: 'info',
    update: 'info',
    restore: 'info',
    unchanged: 'success',
    conflict: 'warning',
    remove: 'danger',
  };

/** One row per source server, plus rows for entries the plan will remove from Agents. */
export function buildMatrix(servers: Record<string, MCPServer>, plan: MCPPlan | null): MatrixRow[] {
  const rows = new Map<string, MatrixRow>(
    Object.entries(servers).map(([name, server]) => [name, { name, server, cells: {} }]),
  );
  for (const change of plan?.changes ?? []) {
    const row = rows.get(change.name) ?? { name: change.name, cells: {} };
    const previous = row.cells[change.target];
    // A Pi migration can affect two files for one target; unchanged must not hide pending work.
    if (
      previous?.action !== 'conflict' &&
      !(change.action === 'unchanged' && previous && writes(previous))
    )
      row.cells[change.target] = change;
    rows.set(change.name, row);
  }
  return [...rows.values()];
}

/** Every MCP target in display order; accounts of an Agent follow the Agents, by name. */
export const mcpOrder = (accounts?: Record<string, unknown>) => [
  ...mcpTargets,
  ...Object.keys(accounts ?? {}).sort(),
];

/** A change that Sync applies; `adopt` only records an entry the Agent already has. `unchanged` and `conflict` do nothing. */
export const writes = (change: { action: string }) =>
  ['add', 'adopt', 'update', 'remove'].includes(change.action);

/** The MCP client a skill target writes to: Factory's skills target is named droid, and agy shares Antigravity's MCP file. */
const MCP_CLIENTS: Record<string, string> = { droid: 'factory', 'antigravity-cli': 'antigravity' };
export const mcpClient = (target: string) => MCP_CLIENTS[target] ?? target;

/** How many servers a scope writes to one Agent, none when it has no MCP file there. A switch-only entry turns a server off, so it does not count. */
/**
 * One server's changes of one kind, with the Agents they reach, in plan order. `places` splits those
 * Agents by project when `roots` is given; one without a root is the global files. A switch is a
 * kind of its own: adding it turns the server off in a project, so it must not read as adding the
 * server there.
 */
export function groupByServer(changes: readonly MCPChange[], roots?: string[]) {
  const groups = new Map<
    string,
    {
      key: string;
      name: string;
      action: string;
      targets: string[];
      places: { root?: string; targets: string[] }[];
    }
  >();
  for (const c of changes) {
    const action = (c.switch && SWITCH_ACTIONS[c.action]) || c.action;
    const key = `${c.name}:${action}`;
    const group = groups.get(key) ?? { key, name: c.name, action, targets: [], places: [] };
    if (!group.targets.includes(c.target)) group.targets.push(c.target);
    const root = roots && projectOf(roots, c);
    let place = group.places.find((p) => p.root === root);
    if (!place) group.places.push((place = { root, targets: [] }));
    if (!place.targets.includes(c.target)) place.targets.push(c.target);
    groups.set(key, group);
  }
  return [...groups.values()];
}

/** What adding or removing a switch does to the global server it names, in the words of the status keys. */
const SWITCH_ACTIONS: Record<string, string> = { add: 'off', remove: 'on' };

export const serverCount = (
  data: {
    source: { servers?: Record<string, MCPServer>; targets: string[] | null };
    paths: Record<string, string>;
  },
  target: string,
) =>
  data.paths[target]
    ? Object.values(data.source.servers ?? {}).filter(
        // A shared server is written only to the projects that use it.
        (s) =>
          !s.disabled && !isShared(s) && (s.targets ?? data.source.targets ?? []).includes(target),
      ).length
    : 0;

export const inside = (root: string, path: string) =>
  path.startsWith(root + '/') || path.startsWith(root + '\\');

/** For each shared server (`global: false`), the projects that use it, sorted. */
export function sharedUsers(source?: {
  servers: Record<string, MCPServer>;
  projects?: Record<string, MCPProject>;
}): Record<string, string[]> {
  const users: Record<string, string[]> = {};
  for (const [name, server] of Object.entries(source?.servers ?? {})) {
    if (isShared(server)) users[name] = [];
  }
  for (const root of Object.keys(source?.projects ?? {}).sort()) {
    for (const name of source?.projects?.[root].use ?? []) users[name]?.push(root);
  }
  return users;
}

/** The projects that override each global server; removing it or making it shared drops those overrides. */
export function globalOverrides(source?: {
  servers: Record<string, MCPServer>;
  projects?: Record<string, MCPProject>;
}): Record<string, string[]> {
  const out: Record<string, string[]> = {};
  for (const root of Object.keys(source?.projects ?? {}).sort()) {
    for (const name of Object.keys(source?.projects?.[root].overrides ?? {})) {
      const server = source?.servers[name];
      if (!server || isShared(server)) continue;
      (out[name] ??= []).push(root);
    }
  }
  return out;
}

/**
 * Whether a change belongs on the MCP page: a global file, a shared server's entry in a
 * project that uses it, or a global server's Pi entry in a project, which only its override
 * writes, or removes once cleared. A project's own server of that name and its switches stay
 * on that project's tab.
 */
export const inPageScope =
  (
    source:
      | { servers: Record<string, MCPServer>; projects?: Record<string, MCPProject> }
      | undefined,
    users: Record<string, string[]>,
  ) =>
  (change: { name: string; target: string; root?: string; switch?: boolean }) => {
    if (!change.root || users[change.name]?.includes(change.root)) return true;
    const server = source?.servers[change.name];
    return (
      change.target === 'pi' &&
      !change.switch &&
      Boolean(server) &&
      !isShared(server) &&
      !source?.projects?.[change.root]?.servers?.[change.name]
    );
  };

/**
 * Where a shared server goes: in each project that uses it, the targets that project's
 * override names, else the server's own, else the project's, else the default. Used by no
 * project, it goes nowhere yet and shows the targets it names.
 */
export function sharedTargets(
  source: {
    targets?: string[] | null;
    servers: Record<string, MCPServer>;
    projects?: Record<string, MCPProject>;
  },
  name: string,
): string[] {
  const users = sharedUsers(source)[name] ?? [];
  // Used by no project yet, it shows the targets it names, if any.
  if (users.length === 0) return [...(source.servers[name]?.targets ?? [])];
  const out: string[] = [];
  for (const root of users) {
    for (const target of sharedInRoot(source, name, root).targets) {
      if (!out.includes(target)) out.push(target);
    }
  }
  return out;
}

/**
 * A shared server as one project that uses it loads it, as sync writes it there: the project's
 * override applied, and the targets it goes to in that project. Targets and tools replace the
 * server's; piOptions and options are merged into it key by key.
 */
/**
 * Whether a project's override of a global server has a Pi entry to change, as sync decides:
 * Pi, or an account of it, loads the server and is among the project's targets.
 */
export function globalOverrideReachesPi(
  source: {
    targets?: string[] | null;
    servers: Record<string, MCPServer>;
    projects?: Record<string, MCPProject>;
    accounts?: Record<string, { agent: string }>;
  },
  name: string,
  root: string,
) {
  const pi = (x: string) => x === 'pi' || source.accounts?.[x]?.agent === 'pi';
  const defaults = source.targets ?? [];
  return (
    (source.servers[name]?.targets ?? defaults).some(pi) &&
    (source.projects?.[root]?.targets ?? defaults).some(pi)
  );
}

export function sharedInRoot(
  source: {
    targets?: string[] | null;
    servers: Record<string, MCPServer>;
    projects?: Record<string, MCPProject>;
  },
  name: string,
  root: string,
): MCPServer & { targets: string[] } {
  const server = source.servers[name] ?? {};
  const project = source.projects?.[root];
  const override = project?.overrides?.[name] ?? {};
  const options = { ...server.options };
  for (const [agent, fields] of Object.entries(override.options ?? {})) {
    options[agent] = { ...options[agent], ...fields };
  }
  return {
    ...server,
    ...(hasToolPolicy(override.tools) && { tools: override.tools }),
    ...(Object.keys(override.piOptions ?? {}).length > 0 && {
      piOptions: { ...server.piOptions, ...override.piOptions },
    }),
    ...(Object.keys(override.options ?? {}).length > 0 && { options }),
    targets: [...(override.targets ?? server.targets ?? project?.targets ?? source.targets ?? [])],
  };
}

/** What a project's override changes, a few words each; empty when it changes nothing. */
export function overrideParts(
  t: (key: string, params?: Record<string, string | number>, fallback?: string) => string,
  override?: MCPOverride,
  /** The shared server, to name the exposure the MCP page gives the other projects. */
  shared?: MCPServer,
): string[] {
  if (!override) return [];
  const parts: string[] = [];
  if (override.targets) {
    parts.push(
      t('mcp.override.partTargets', {
        targets: override.targets.length
          ? override.targets.map(targetLabel).join(', ')
          : t('mcp.override.noAgents'),
      }),
    );
  }
  const { exposure, ...otherPi } = override.piOptions ?? {};
  if (exposure !== undefined) {
    const short = (x: unknown) => t(`mcp.piExposureShort.${String(x)}`, undefined, String(x));
    parts.push(
      shared
        ? t('mcp.override.partExposureFrom', {
            value: short(exposure),
            shared: short(shared.piOptions?.exposure ?? 'codemode'),
          })
        : t('mcp.override.partExposure', { value: short(exposure) }),
    );
  }
  if (hasToolPolicy(override.tools)) {
    parts.push(t('mcp.tools.chip', { summary: toolSummary(t, override.tools) }));
  }
  // Settings only config.yaml holds still make the project differ, so they are named too.
  if (Object.keys(otherPi).length > 0 || Object.keys(override.options ?? {}).length > 0) {
    parts.push(t('mcp.override.partOther'));
  }
  return parts;
}

/** The mcp.projects root a change belongs to, if any. */
// The plan says so outright, because Claude Code's off list is written to the global file
// rather than to anything under the folder it turns a server off for.
export const projectOf = (roots: string[], change: MCPChange) =>
  change.root ?? roots.find((root) => inside(root, change.path));

export function countActions(changes: MCPChange[]): Record<string, number> {
  const counts: Record<string, number> = {};
  for (const change of changes) counts[change.action] = (counts[change.action] ?? 0) + 1;
  return counts;
}

/** The project a change turns a server off for, when it edits Claude Code's off list. */
// That list is the one project destination outside its root: it sits in ~/.claude.json, next
// to the user-scope servers, so the path alone reads as a change to the global server.
export const offListFor = (change: MCPChange) =>
  change.root && !inside(change.root, change.path) ? change.root : undefined;

export function groupByFile(changes: MCPChange[]) {
  const files = new Map<
    string,
    { key: string; target: string; path: string; offListFor?: string; changes: MCPChange[] }
  >();
  for (const change of changes) {
    const key = `${change.path}\0${offListFor(change) ?? ''}`;
    const file = files.get(key) ?? {
      key,
      target: change.target,
      path: change.path,
      offListFor: offListFor(change),
      changes: [],
    };
    file.changes.push(change);
    files.set(key, file);
  }
  return [...files.values()];
}

// ponytail: keyed on the backend Change.Message text; add a reason code to mcp.Change if these start drifting.
const shadowMessage =
  'a local scope server of the same name in ~/.claude.json overrides this one in this project; remove it with:';

// Keyed by how the message starts: some end in a path or a command.
const conflictKeys: Record<string, string> = {
  [shadowMessage]: 'mcp.claudeLocalShadow',
  'managed by another Skillshare config': 'mcp.conflictOtherConfig',
  'left over from a Skillshare config that was removed; import it or explicitly replace this entry':
    'mcp.conflictOrphaned',
  'Agent setting changed since sync; import it before removing the cleared setting':
    'mcp.conflictChanged',
  'Agent configuration changed; import it or explicitly replace this entry': 'mcp.conflictChanged',
  'existing entry is not managed; import it to explicitly adopt it': 'mcp.conflictUnmanaged',
  'existing entry is a Pi project override of a global server; replace it, or remove the override with /mcp in Pi':
    'mcp.conflictPiOverride',
  'entry changed after the backup; restore would overwrite newer changes':
    'mcp.conflictAfterBackup',
};

const conflictPrefix = (message: string) =>
  Object.keys(conflictKeys).find((k) => message.startsWith(k)) ?? '';

/** The sentence for a pin warning: an image without a tag, or a package without a version. */
export const pinFindingKey = (f: { message: string; subject?: string }) =>
  f.message.includes(` runs image ${f.subject} `)
    ? 'mcp.check.finding.pinTag'
    : 'mcp.check.finding.pinVersion';

// A live check's tool-change warnings, as internal/mcp/check_pins.go words them.
const toolChangeKeys: Record<string, string> = {
  'description or input schema changed since it was pinned: ': 'mcp.check.finding.toolChanged',
  'new since it was pinned: ': 'mcp.check.finding.toolAdded',
};
const toolChangeReview = '; review it, then run ';

/** The sentence key and tool names of a tool-change warning; undefined for any other message. */
export const parseToolChange = (message: string) => {
  const prefix = Object.keys(toolChangeKeys).find((p) => message.startsWith(p));
  const end = message.indexOf(toolChangeReview);
  return prefix && end > prefix.length
    ? { key: toolChangeKeys[prefix], tools: message.slice(prefix.length, end) }
    : undefined;
};

export const describeMessage = (t: (key: string) => string, message = '') => {
  const start = conflictPrefix(message);
  return start ? t(conflictKeys[start]) + message.slice(start.length) : message;
};

// What the server says about a snippet or file it cannot read. It words them for a sync,
// where "target was not changed" matters; a paste has no target to change.
const importErrorKeys: Record<string, string> = {
  'invalid hermes YAML configuration': 'mcp.importError.yaml',
  'MCP YAML configuration must not use aliases or merges': 'mcp.importError.yamlAliases',
  'HERMES_HOME must be absolute': 'mcp.hermesHomeAbsolute',
  'Hermes transport is not supported; only stdio and Streamable HTTP can be imported':
    'mcp.hermesTransportUnsupported',
  'OPENCLAW_CONFIG_PATH must be absolute': 'mcp.openclawPathAbsolute',
  'OPENCLAW_STATE_DIR must be absolute': 'mcp.openclawPathAbsolute',
  'OPENCLAW_HOME must be absolute': 'mcp.openclawPathAbsolute',
  'OpenClaw transport is not supported; only stdio and Streamable HTTP can be imported':
    'mcp.openclawTransportUnsupported',
  'OpenClaw connects to a url without transport with SSE; only Streamable HTTP can be imported':
    'mcp.openclawSSEDefault',
  'OpenClaw config uses $include; move mcp.servers into openclaw.json to sync it':
    'mcp.openclawInclude',
  'invalid JSON/JSONC; target was not changed': 'mcp.importError.json',
  'invalid server JSON': 'mcp.importError.json',
  'invalid TOML; target was not changed': 'mcp.importError.toml',
  'no MCP entries found': 'mcp.importError.noEntries',
  'source saved; unresolved conflicts prevented adoption': 'mcp.importError.notAdopted',
  'no MCP entries found; select the matching client format': 'mcp.importError.noEntries',
};

// import.go's warning for an Agent's field left out; the suffix marks a guessed format.
const agentFieldWarning =
  /^Agent-specific field not imported: (\S+)(; import the config with --from <agent> to keep it)?$/;

/** An import warning in the UI's words. pickable: the dialog offers the source Agent, so a guessed format's field can be kept there. */
export const describeImportWarning = (
  t: (key: string, params?: Record<string, string>) => string,
  message: string,
  pickable: boolean,
) => {
  const m = agentFieldWarning.exec(message);
  if (!m) return message;
  return t(m[2] && pickable ? 'mcp.importWarn.agentFieldPick' : 'mcp.importWarn.agentField', {
    field: m[1],
  });
};

const kiloProjectEnvPrefix = 'Kilo Code MCP ';
const kiloProjectEnvSuffix =
  ': Kilo does not allow environment references in project config and ignores the whole file when it finds one; remove fromEnv here or define this server in global mode';

/** Localizes the errors people can act on: an unreadable snippet, and the Kilo project error, whose leading project path is kept. */
/** The server's refusals of a field in options, by i18n key; the groups are the Agent, the field and, for a credential, the reference to use. */
const agentOptionErrors: [RegExp, string][] = [
  [/options\.([\w-]+) cannot set ([\w.-]+); Skillshare writes that field/, 'mcp.agentOptionsTaken'],
  [
    /options\.([\w-]+)\.(\S+) holds a credential as plain text; make the whole value an environment reference, (\S+)$/,
    'mcp.agentOptionsSecret',
  ],
  [
    /options\.([\w-]+)\.(\S+) holds a credential, and [\w-]+ cannot read an environment reference there/,
    'mcp.agentOptionsNoSecret',
  ],
  [
    /options\.([\w-]+)\.(\S+) must be a string, number, boolean, list of those, or a mapping of them/,
    'mcp.agentOptionsBad',
  ],
];

// OpenClaw errors that name a field or variable, passed to the sentence as name.
const openClawErrors: [RegExp, string][] = [
  [/OpenClaw toolFilter/, 'mcp.openclawToolFilter'],
  [/OpenClaw reads only upper-case environment variables; rename (\S+)/, 'mcp.openclawEnvUpper'],
  [/options\.openclaw cannot set (\S+); OpenClaw refuses that name/, 'mcp.openclawOptionRefused'],
];

export const describeError = (
  t: (key: string, params?: Record<string, string>) => string,
  message = '',
) => {
  if (importErrorKeys[message]) return t(importErrorKeys[message]);
  for (const [pattern, key] of agentOptionErrors) {
    const m = pattern.exec(message);
    if (m) return t(key, { agent: targetLabel(m[1]), field: m[2], ...(m[3] && { example: m[3] }) });
  }
  for (const [pattern, key] of openClawErrors) {
    const m = pattern.exec(message);
    if (m) return t(key, { name: m[1] ?? '' });
  }
  const start = message.indexOf(kiloProjectEnvPrefix);
  if (start < 0) return message;
  const nameStart = start + kiloProjectEnvPrefix.length;
  const end = message.indexOf(kiloProjectEnvSuffix, nameStart);
  if (end < 0) return message;
  return (
    message.slice(0, start) + t('mcp.kilocodeProjectEnv', { name: message.slice(nameStart, end) })
  );
};

/** Pi entry fields Skillshare writes from the server's own settings; the backend refuses them in piOptions. */
const piOwnFields = new Set([
  'command',
  'args',
  'env',
  'url',
  'headers',
  'transport',
  'disabled',
  'type',
  'settings',
  'autoEnableCodemode',
]);

/** pi-mcp-adapter fields Pi's built-in MCP does not read; the backend refuses them. The first three are what tools now holds. The adapter's auth is a string; Pi's own (0.99.2) is an object. */
const adapterToolFields = new Set(['directTools', 'includeTools', 'excludeTools']);
const adapterFields = new Set([
  'approveTools',
  'auth',
  'bearerToken',
  'bearerTokenEnv',
  'bearerTokenStore',
  'caFile',
  'debug',
  'exposeResources',
  'idleTimeout',
  'inheritEnv',
  'lifecycle',
  'protocolVersion',
  'requestHeadersCommand',
  'requestTimeoutMs',
  'searchKeywords',
  'socket',
  'tasks',
  'toolPrefix',
  'trace',
]);

export const piExposures = ['codemode', 'codemode-deferred', 'deferred', 'direct', 'hidden'];

/** Pi's exposure modes to pick from. The old alias of codemode is listed only where it is set. */
export const piExposureOptions = (t: (key: string) => string, current: string) =>
  piExposures
    .filter((value) => value !== 'codemode-deferred' || value === current)
    .map((value) => ({
      value,
      label: t(`mcp.piExposureShort.${value}`),
      description: t(`mcp.piExposure.${value}`),
      trailing: value,
    }));

/** Mirrors validatePiBuiltinOptions: Pi 1.0 trusts oauth.authServerMetadataUrl, so it must be https except on loopback. */
const metadataURL = (value: unknown) => {
  if (typeof value !== 'string') return false;
  try {
    const u = new URL(value);
    const loopback = ['localhost', '127.0.0.1', '[::1]'].includes(u.hostname);
    return (
      Boolean(u.host) &&
      !u.username &&
      !u.password &&
      (u.protocol === 'https:' || (u.protocol === 'http:' && loopback))
    );
  } catch {
    return false;
  }
};

/**
 * piOptions as typed. An empty box sets nothing; `invalid` is text that is not a JSON object, `taken` a field Skillshare writes,
 * `adapter`/`adapterTools` a pi-mcp-adapter field, and `overlap` Pi's toolExposure while the server has a tool policy (`tools`), which writes it.
 */
export const parsePiOptions = (
  text: string,
  tools = false,
): {
  value?: Record<string, unknown>;
  invalid?: true;
  taken?: string;
  bad?: string;
  adapter?: string;
  adapterTools?: string;
  overlap?: string;
} => {
  if (!text.trim()) return {};
  try {
    const value: unknown = JSON.parse(text);
    if (!value || typeof value !== 'object' || Array.isArray(value)) return { invalid: true };
    const keys = Object.keys(value);
    const taken = keys.find((key) => piOwnFields.has(key));
    if (taken) return { taken };
    const adapterTools = keys.find((key) => adapterToolFields.has(key));
    if (adapterTools) return { adapterTools };
    const options = value as Record<string, unknown>;
    const object = (v: unknown): v is Record<string, unknown> =>
      Boolean(v) && typeof v === 'object' && !Array.isArray(v);
    const adapter = keys.find(
      (key) => adapterFields.has(key) && !(key === 'auth' && object(options.auth)),
    );
    if (adapter) return { adapter };
    const overlap = tools ? keys.find((key) => key === 'toolExposure') : undefined;
    if (overlap) return { overlap };
    if ('exposure' in options && !piExposures.includes(options.exposure as string))
      return { bad: 'exposure' };
    if (
      'toolExposure' in options &&
      (!object(options.toolExposure) ||
        Object.values(options.toolExposure).some((v) => !piExposures.includes(v as string)))
    )
      return { bad: 'toolExposure' };
    if ('timeout' in options && (typeof options.timeout !== 'number' || options.timeout <= 0))
      return { bad: 'timeout' };
    if ('cwd' in options && typeof options.cwd !== 'string') return { bad: 'cwd' };
    if ('description' in options && typeof options.description !== 'string')
      return { bad: 'description' };
    if ('enabled' in options && typeof options.enabled !== 'boolean') return { bad: 'enabled' };
    if ('oauth' in options) {
      if (!object(options.oauth)) return { bad: 'oauth' };
      for (const key of ['clientId', 'clientSecret', 'callbackUrl', 'scope', 'clientName']) {
        if (key in options.oauth && typeof options.oauth[key] !== 'string')
          return { bad: `oauth.${key}` };
      }
      const port = options.oauth.callbackPort;
      if (
        port !== undefined &&
        (!Number.isInteger(port) || Number(port) < 1 || Number(port) > 65535)
      )
        return { bad: 'oauth.callbackPort' };
      const oauth = options.oauth;
      if (
        'clientRegistration' in oauth &&
        oauth.clientRegistration !== 'auto' &&
        oauth.clientRegistration !== 'dcr' &&
        oauth.clientRegistration !== 'cimd'
      )
        return { bad: 'oauth.clientRegistration' };
      if (oauth.clientRegistration === 'cimd') {
        for (const key of ['clientId', 'clientName']) {
          if (key in oauth) return { bad: `oauth.${key}` };
        }
        if ('callbackUrl' in oauth) {
          try {
            const callback = new URL(oauth.callbackUrl as string);
            if (
              callback.protocol !== 'http:' ||
              !['localhost', '127.0.0.1'].includes(callback.hostname) ||
              callback.pathname !== '/callback' ||
              callback.username ||
              callback.password ||
              callback.search ||
              callback.hash ||
              (callback.port && port !== undefined && Number(callback.port) !== port)
            )
              return { bad: 'oauth.callbackUrl' };
          } catch {
            return { bad: 'oauth.callbackUrl' };
          }
        }
      }
      if (
        'authServerMetadataUrl' in options.oauth &&
        !metadataURL(options.oauth.authServerMetadataUrl)
      )
        return { bad: 'oauth.authServerMetadataUrl' };
    }
    if (
      'auth' in options &&
      (!object(options.auth) || typeof options.auth.provider !== 'string' || !options.auth.provider)
    )
      return { bad: 'auth.provider' };
    return { value: options };
  } catch {
    return { invalid: true };
  }
};

/** Mirrors mcp.toolPattern: a tool name in which * matches any characters. */
export const toolNamePattern = /^[^\s,?[\]{}]+$/;

const matchTool = (pattern: string, tool: string) =>
  new RegExp(`^${pattern.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*')}$`).test(tool);

/** Mirrors mcp.ToolPolicy.validate: Deny removes every tool Allow keeps, which the server refuses to save. */
export const denyRemovesAll = (tools: MCPToolPolicy) =>
  Boolean(tools.allow?.length) &&
  tools.allow!.every(
    (tool) => !tool.includes('*') && (tools.deny ?? []).some((pattern) => matchTool(pattern, tool)),
  );

/** Whether a tool reaches the model: Allow is empty or keeps it, and Deny does not remove it. */
export const toolAllowed = (tools: MCPToolPolicy, tool: string) =>
  (!tools.allow?.length || tools.allow.some((pattern) => matchTool(pattern, tool))) &&
  !(tools.deny ?? []).some((pattern) => matchTool(pattern, tool));

/** The Deny rule other than the tool's own name that removes it, which ticking the tool cannot undo. */
export const toolBlockedBy = (tools: MCPToolPolicy, tool: string) =>
  (tools.deny ?? []).find((pattern) => pattern !== tool && matchTool(pattern, tool));

/**
 * Ticks or unticks one tool by its exact name. Unticking denies it; ticking drops its own Deny entry and,
 * when a non-empty Allow still leaves it out, allows it by name.
 */
export const setToolChecked = (tools: MCPToolPolicy, tool: string, on: boolean): MCPToolPolicy => {
  const deny = tools.deny ?? [];
  if (!on) return deny.includes(tool) ? tools : { ...tools, deny: [...deny, tool] };
  const next = { ...tools, deny: deny.filter((name) => name !== tool) };
  if (next.allow?.length && !next.allow.some((pattern) => matchTool(pattern, tool)))
    next.allow = [...next.allow, tool];
  return next;
};

/** Mirrors mcp.toolPolicyGaps: Codex and Copilot list exact tool names, so they hold part of a policy; another Agent with a gap holds none of it. */
const namedToolClients = new Set(['codex', 'copilot']);

/** What each selected Agent does with a tool policy: follows all of it, part of it (with the parts it drops), or none. */
export const toolOutcomes = (rendered: { target: string; toolGaps?: string[] }[]) => {
  const full: string[] = [];
  const partial: { target: string; gaps: string[] }[] = [];
  const none: string[] = [];
  for (const { target, toolGaps } of rendered) {
    const gaps = toolGaps ?? [];
    if (!gaps.length) full.push(target);
    else if (namedToolClients.has(mcpClient(target))) partial.push({ target, gaps });
    else none.push(target);
  }
  return { full, partial, none };
};

/** An example rule for the server's tools: their shared prefix, such as clickup_, before delete_*. */
export const toolRuleExample = (names: string[]) => {
  let prefix = names[0] ?? '';
  for (const name of names) while (!name.startsWith(prefix)) prefix = prefix.slice(0, -1);
  const cut = Math.max(prefix.lastIndexOf('_'), prefix.lastIndexOf('-'));
  return `${names.length > 1 && cut > 0 ? prefix.slice(0, cut + 1) : ''}delete_*`;
};

/** The Allow and Deny entries a loaded tool row does not show: patterns, and names the server does not list. */
export const toolRules = (tools: MCPToolPolicy, names: string[]) => ({
  allow: (tools.allow ?? []).filter((entry) => !names.includes(entry)),
  deny: (tools.deny ?? []).filter((entry) => !names.includes(entry)),
});

/** Whether a policy says anything; an empty one is no policy. */
export const hasToolPolicy = (tools?: MCPToolPolicy): tools is MCPToolPolicy =>
  Boolean(tools?.allow?.length || tools?.deny?.length);

/** The policy without its empty parts, or undefined when nothing is left. */
export const cleanToolPolicy = (tools?: MCPToolPolicy): MCPToolPolicy | undefined =>
  hasToolPolicy(tools)
    ? {
        ...(tools.allow?.length && { allow: tools.allow }),
        ...(tools.deny?.length && { deny: tools.deny }),
      }
    : undefined;

/** A policy in plain words, e.g. "Only 3 allowed, 1 excluded". */
export const toolSummary = (
  t: (key: string, params?: Record<string, string | number>) => string,
  tools: MCPToolPolicy,
) => {
  const allow = tools.allow?.length ?? 0;
  const deny = tools.deny?.length ?? 0;
  if (allow && deny) return t('mcp.tools.summaryBoth', { allow, deny });
  const [key, count] = allow
    ? (['mcp.tools.summaryAllow', allow] as const)
    : (['mcp.tools.summaryDeny', deny] as const);
  return t(plural(key, count), { count });
};

/** The parts of a tool policy an Agent does not apply, as the backend names them: allow, deny, allow patterns, deny patterns. */
export const toolGapKey = (gap: string) => `mcp.tools.gap.${gap.replace(' patterns', 'Patterns')}`;

/** Just past the "(" of the last top-level pair of parentheses, or -1. */
const topLevelGroupStart = (text: string) => {
  let depth = 0;
  for (let i = text.length - 1; i >= 0; i--) {
    if (text[i] === ')') depth++;
    else if (text[i] === '(' && --depth === 0) return i + 1;
  }
  return -1;
};

const toolNoticePrefix = 'tool policy not applied for ';

/** A plan notice or check finding about a tool policy, "tool policy not applied for codex: allow patterns (docs, wiki)", taken apart. */
export const parseToolNotice = (message: string) => {
  if (!message.startsWith(toolNoticePrefix)) return undefined;
  const rest = message.slice(toolNoticePrefix.length);
  const colon = rest.indexOf(': ');
  if (colon < 0) return undefined;
  // The servers are in the last parentheses; a project server's root is nested in its own.
  const open = rest.endsWith(')') ? topLevelGroupStart(rest) : -1;
  const names = open > 0 ? rest.slice(open, -1) : '';
  const end = open > 0 ? open - 2 : rest.length;
  return {
    target: rest.slice(0, colon),
    gaps: rest.slice(colon + 2, end).split(', '),
    names: names ? names.split(', ') : [],
  };
};

/** A synced Claude entry that a local-scope server of the same name hides in this project. */
export const isShadowed = (change: MCPChange) =>
  change.action !== 'conflict' && Boolean(change.message?.startsWith(shadowMessage));

/**
 * Conflicts the user can settle by importing the Agent entry or replacing it with the
 * source. A live owning config is not one of them: it has to release the entry itself,
 * so a button here would do nothing. One that was removed never can, hence conflictOrphaned.
 */
export const isResolvable = (change: MCPChange) =>
  change.action === 'conflict' &&
  [
    'mcp.conflictChanged',
    'mcp.conflictUnmanaged',
    'mcp.conflictOrphaned',
    'mcp.conflictPiOverride',
  ].includes(conflictKeys[conflictPrefix(change.message ?? '')]);

/** The other Agents whose entry of the server still conflicts in the same scope: the global source, or one mcp.projects root. */
export const otherConflicts = (
  changes: MCPChange[],
  conflict: { target: string; name: string },
  project?: string,
) => [
  ...new Set(
    changes
      .filter(
        (c) =>
          c.name === conflict.name &&
          c.target !== conflict.target &&
          (c.root ?? '') === (project ?? '') &&
          isResolvable(c),
      )
      .map((c) => c.target),
  ),
];

/** Whether importing can settle a conflict. It reads the Agent's global file, which never holds a project's switch,
 * and Pi's project override has no server to import. */
export const canImportConflict = (change: MCPChange) =>
  isResolvable(change) &&
  !change.switch &&
  conflictKeys[conflictPrefix(change.message ?? '')] !== 'mcp.conflictPiOverride';

/** Agents a project can turn a global server off for: those it uses, that the server reaches and that have a switch. */
export const switchTargets = (
  server: MCPServer,
  defaults: string[],
  projectTargets: readonly string[],
) =>
  (server.targets ?? defaults).filter(
    (x) => mcpOffTargets.includes(x) && projectTargets.includes(x),
  );

/** The Agents a server of one scope goes to. A switch that names none follows the scope's, where the Agent has a switch, as sync works it out. */
export const reachOf = (server: MCPServer, defaults: string[]) =>
  server.disabled
    ? switchTargets(server, defaults, server.targets ?? defaults)
    : (server.targets ?? defaults);

/** Whether a server follows the defaults. A shared server follows each project's instead. */
export const followsDefaults = (server: MCPServer) => !isShared(server) && !server.targets;

/** Whether two target lists name the same Agents, in any order. A list never repeats one. */
export const sameTargets = (a: readonly string[], b: readonly string[]) =>
  a.length === b.length && a.every((x) => b.includes(x));

/** Whether a server reached by URL can go to these defaults: Claude Desktop's file takes stdio only. */
export const defaultsTakeServer = (defaults: readonly string[], http: boolean) =>
  !(http && defaults.includes('claude-desktop'));

/**
 * Whether a server's own list can be dropped to follow the defaults. A switch-only entry keeps
 * its list, as it can turn off only some Agents.
 */
export const canFollowDefaults = (
  server: MCPServer,
  defaults: readonly string[],
  offered: readonly string[],
) =>
  !isShared(server) &&
  !server.disabled &&
  Boolean(server.targets) &&
  defaults.some((x) => offered.includes(x)) &&
  defaultsTakeServer(defaults, Boolean(server.url));

/**
 * Whether ticks are saved as following the defaults: they match them, and the server followed
 * them before the ticks changed. A switch-only entry keeps its list.
 */
export const keepsFollowing = (
  follow: boolean,
  ticks: readonly string[],
  defaults: readonly string[],
  disabled = false,
) => follow && !disabled && ticks.length > 0 && sameTargets(ticks, defaults);

/** Display names for the MCP clients, as in their own docs. */
export const targetLabel = (target: string) =>
  ({
    pi: 'Pi',
    'pi-roam': 'Pi Roam',
    omp: 'Oh My Pi',
    claude: 'Claude',
    codex: 'Codex',
    cursor: 'Cursor',
    vscode: 'VS Code',
    opencode: 'OpenCode',
    kilocode: 'Kilo Code',
    grok: 'Grok',
    antigravity: 'Antigravity',
    amp: 'Amp',
    'claude-desktop': 'Claude Desktop',
    cline: 'Cline',
    commandcode: 'Command Code',
    copilot: 'Copilot CLI',
    droid: 'Droid',
    factory: 'Factory',
    gemini: 'Gemini CLI',
    goose: 'Goose',
    hermes: 'Hermes Agent',
    junie: 'Junie',
    kiro: 'Kiro',
    lmstudio: 'LM Studio',
    muse: 'Muse Code',
    openclaw: 'OpenClaw',
    warp: 'Warp',
    windsurf: 'Windsurf',
    zed: 'Zed',
  })[target] ?? target;

/** Splits a command line into words, honouring single and double quotes. */
// ponytail: no backslash escapes; a word holding both quote kinds needs the YAML config.
export function splitCommand(line: string): string[] {
  const words: string[] = [];
  let word = '';
  let quote = '';
  let started = false;
  for (const ch of line) {
    if (quote) {
      if (ch === quote) quote = '';
      else word += ch;
    } else if (ch === '"' || ch === "'") {
      quote = ch;
      started = true;
    } else if (/\s/.test(ch)) {
      if (started) words.push(word);
      word = '';
      started = false;
    } else {
      word += ch;
      started = true;
    }
  }
  if (started) words.push(word);
  return words;
}

export const joinCommand = (words: string[]) =>
  words
    .map((w) => (w === '' || /[\s"']/.test(w) ? (w.includes("'") ? `"${w}"` : `'${w}'`) : w))
    .join(' ');

export const describeEndpoint = (server: MCPServer) =>
  server.url ?? joinCommand([server.command ?? '', ...(server.args ?? [])]);

/** Backup IDs start with the Unix time in nanoseconds. */
export const backupTime = (id: string) => new Date(Number(id.split('-')[0]) / 1e6);

// The plan's notices come from internal/mcp worded in English; each known one maps to a key, and any
// other is shown as sent. A legacy notice ends in ": <servers>", a tool policy one in " (<servers>)".
const noticeKeys: Record<string, string> = {
  "Pi's built-in MCP needs Pi 0.99.0 or later; on older Pi these servers stop loading until Pi is updated. If pi-mcp-adapter or pi-mcp-extension is still installed in Pi, remove it, because it can take the place of Pi's built-in MCP":
    'mcp.notice.piBuiltin',
  "OpenCode 2 ignores a project entry that only turns a server off, so the server stays on there. Skillshare writes the server's type and command or url only when its global config defines the server; add it there, or turn it off in OpenCode's global config":
    'mcp.notice.openCodeSwitch',
};
const legacyNoticeKeys: Record<string, string> = {
  'Pi now uses its built-in MCP; the next sync updates the config': 'mcp.notice.piExtension',
  'piOptionsPrune is no longer used; the next sync removes it': 'mcp.notice.piOptionsPrune',
  'directTools, includeTools and excludeTools become tool settings; the next sync converts them':
    'mcp.notice.piTools',
  'directTools, includeTools or excludeTools the server already covers, or that are not tool lists, are dropped; the next sync removes them':
    'mcp.notice.piToolsDropped',
};
const ADAPTER_OPTIONS = /^Pi's built-in MCP does not read (.+); the next sync removes them: (.+)$/;
const OVERRIDE_NO_PI =
  /^mcp\.projects: (.+) overrides Pi's exposure of (.+), but Pi does not load it there; nothing is written for it$/;
export const mcpNotice = (
  t: (key: string, params?: Record<string, string>) => string,
  notice: string,
) => {
  if (noticeKeys[notice]) return t(noticeKeys[notice]);
  const cut = notice.lastIndexOf(': ');
  const key = cut > 0 ? legacyNoticeKeys[notice.slice(0, cut)] : undefined;
  if (key) return t(key, { names: notice.slice(cut + 2) });
  const adapter = ADAPTER_OPTIONS.exec(notice);
  if (adapter) return t('mcp.notice.adapterOptions', { fields: adapter[1], names: adapter[2] });
  const noPi = OVERRIDE_NO_PI.exec(notice);
  if (noPi) return t('mcp.notice.overrideNoPi', { project: noPi[1], name: noPi[2] });
  const policy = parseToolNotice(notice);
  if (!policy) return notice;
  const parts = policy.gaps.map((gap) => t(toolGapKey(gap))).join(t('mcp.tools.partSeparator'));
  return t('mcp.notice.toolPolicy', {
    agent: targetLabel(policy.target),
    parts,
    names: policy.names.join(', '),
  });
};

/** A project's Agent files to list: those sync writes (the project's targets, and the ones its own servers pick), and any other already there. */
export const projectFileTargets = (
  targets: readonly string[],
  servers: Record<string, MCPServer>,
  existing: readonly string[],
  paths: Record<string, string>,
) =>
  [
    ...new Set([
      ...targets,
      ...Object.values(servers).flatMap((s) => s.targets ?? targets),
      ...existing,
    ]),
  ]
    .filter((x) => paths[x])
    .sort();

/** What saving `picked` changes: one `using` per project that turns the server on or off. */
export function usingChanges(name: string, saved: string[], picked: string[]) {
  return [
    ...saved.filter((x) => !picked.includes(x)).map((project) => ({ project, name, using: false })),
    ...picked.filter((x) => !saved.includes(x)).map((project) => ({ project, name, using: true })),
  ];
}

/** A server and the Agents that load it in one project. */
export interface ServerReach {
  name: string;
  targets: string[];
}

/**
 * Which Agents load each server in a project, by where the server is defined. A global server
 * loads from the Agent's global file, so it also reaches Agents outside the project's targets,
 * and one turned off here still loads in Agents that have no per-project switch.
 * Every account of an Agent reads the project's files.
 */
export function projectReach(
  source: Parameters<typeof sharedInRoot>[0] & { accounts?: Record<string, { agent: string }> },
  root: string,
): Record<'global' | 'shared' | 'own', ServerReach[]> {
  const project = source.projects?.[root] ?? {};
  const defaults = source.targets ?? [];
  const targets = project.targets ?? defaults;
  const entries = project.servers ?? {};
  const all = Object.entries(source.servers).sort(([a], [b]) => a.localeCompare(b));
  const withAccounts = (agents: string[]) => {
    const accounts = Object.entries(source.accounts ?? {})
      .filter(([, { agent }]) => agents.includes(agent))
      .map(([name]) => name);
    return [...new Set([...agents, ...accounts])];
  };
  // Claude keeps its switches per account: one that names its Agents leaves its accounts alone.
  const switchedOff = (entry: MCPServer) => {
    const off = (entry.targets ?? targets).filter((x) => mcpOffTargets.includes(x));
    return entry.targets
      ? [...off, ...withAccounts(off.filter((x) => x !== 'claude'))]
      : withAccounts(off);
  };
  return {
    global: all
      // A global server no Agent receives is active nowhere.
      .filter(([name, s]) => !isShared(s) && (entries[name] || s.targets?.length !== 0))
      .map(([name, server]) => {
        const entry = entries[name];
        const taken = !entry
          ? []
          : entry.disabled
            ? switchedOff(entry)
            : withAccounts(entry.targets ?? targets);
        return { name, targets: (server.targets ?? defaults).filter((x) => !taken.includes(x)) };
      }),
    shared: all
      .filter(([, s]) => isShared(s))
      .map(([name]) => ({
        name,
        targets: project.use?.includes(name)
          ? withAccounts(sharedInRoot(source, name, root).targets)
          : [],
      })),
    own: Object.entries(entries)
      .filter(([, s]) => !s.disabled)
      .map(([name, s]) => ({ name, targets: withAccounts(s.targets ?? targets) })),
  };
}
