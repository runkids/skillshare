import { useContext, useRef, useState, type ReactNode } from 'react';
import { Check, KeyRound, Link2, Plus, SquareTerminal, X } from 'lucide-react';
import { mcpApi, mcpOffTargets, mcpTargets, type MCPMutation, type MCPServer } from '../../api/mcp';
import { useAvailableTargetsQuery, useSyncedTargetsQuery } from '../../hooks/useSharedQueries';
import { shortenHome } from '../../lib/paths';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import { useDraftClose } from '../../hooks/useDraftClose';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import { Select } from '../Input';
import { isolatedPath, useT, plural } from '../../i18n';
import { useAppContext } from '../../context/AppContext';
import AgentOptionsFields from './AgentOptionsFields';
import PiSettingsFields from './PiSettingsFields';
import ToolPolicyFields from './ToolPolicyFields';
import MCPConfigView, { MCPConfigHint } from './MCPConfigView';
import MCPProjectPicker from './MCPProjectPicker';
import SectionNav from '../SectionNav';
import { agentSection, serverSections } from './serverSections';
import {
  cleanToolPolicy,
  describeError,
  hasToolPolicy,
  targetLabel,
  usingChanges,
  keepsFollowing,
  defaultsTakeServer,
} from './mcpView';
import { MCPAccountAgents, MCPTargetOrder } from './targetOrder';
import {
  initialServerDraft,
  serveSkillsCommand,
  serveSkillsTarget,
  validateServerDraft,
  copyKey,
  type AddMode,
  type CopyableServer,
  type DraftPatch,
  type EnvRow,
  type ServerDraft,
  type ServerValidation,
} from './mcpServerDraft';

/**
 * For the Skillshare tab: the skills targets that can be served, and the Agents that already get skills by sync.
 * A root under mcp.projects adds its own project targets (app@claude), which live in the global config too.
 */
function useSkillTargets(enabled: boolean, project?: string) {
  const own = useSyncedTargetsQuery({ enabled });
  const tools = useAvailableTargetsQuery({ enabled });
  const on = (own.data?.targets ?? []).filter(
    (x) =>
      x.skillsEnabled &&
      (!x.project || (project !== undefined && shortenHome(x.project) === shortenHome(project))),
  );
  // A target syncs skills to its Agent, named after the @ in a project target; a tool also reads other targets' folders (universal's ~/.agents/skills).
  const synced = new Set([
    ...on.map((x) => x.agent ?? x.name.slice(x.name.lastIndexOf('@') + 1)),
    ...(tools.data?.targets ?? []).filter((x) => x.readsFrom?.length).map((x) => x.name),
  ]);
  return { names: on.map((x) => x.name), synced };
}

// Pi has its own section. Roam only accepts portable fields.
const optionAgents = mcpTargets.filter((x) => x !== 'pi' && x !== 'pi-roam');

const isURL = (text: string) => /^https?:\/\//i.test(text.trim());

const valueMap = (rows: EnvRow[]) =>
  Object.fromEntries(
    rows
      .filter((r) => r.key.trim())
      .map((r) => [r.key.trim(), r.fromEnv ? { fromEnv: r.value.trim() } : r.value]),
  );

interface RowsProps {
  label: string;
  hint: string;
  keyLabel: string;
  keyPlaceholder: string;
  addLabel: string;
  removeLabel: string;
  rows: EnvRow[];
  onChange: (rows: EnvRow[]) => void;
  disabled: boolean;
}

/** Name, where the value comes from, value: the same three fields for environment variables and for HTTP headers. */
function ValueRows({
  label,
  hint,
  keyLabel,
  keyPlaceholder,
  addLabel,
  removeLabel,
  rows,
  onChange,
  disabled,
}: RowsProps) {
  const t = useT();
  const patch = (id: string, change: Partial<EnvRow>) =>
    onChange(rows.map((r) => (r.id === id ? { ...r, ...change } : r)));
  return (
    <div className="ss-fld">
      <span className="text-[13px] font-semibold">{label}</span>
      <div className="ss-list !shadow-none">
        {rows.map((r) => (
          <div key={r.id} className="ss-r !min-h-12 !px-3 !py-1.5">
            <span className="ss-inp min-w-0 flex-1 font-mono">
              <input
                value={r.key}
                onChange={(e) => patch(r.id, { key: e.target.value })}
                placeholder={keyPlaceholder}
                aria-label={keyLabel}
                disabled={disabled}
              />
            </span>
            <Select
              className="w-[170px] shrink-0"
              value={r.fromEnv ? 'env' : 'value'}
              onChange={(v) => patch(r.id, { fromEnv: v === 'env' })}
              options={[
                { value: 'env', label: t('mcp.fromEnvironment') },
                { value: 'value', label: t('mcp.literalValue') },
              ]}
              disabled={disabled}
            />
            <span className="ss-inp min-w-0 flex-1 font-mono">
              <input
                value={r.value}
                onChange={(e) => patch(r.id, { value: e.target.value })}
                placeholder={r.fromEnv ? 'VARIABLE' : ''}
                aria-label={t(r.fromEnv ? 'mcp.fromEnvironment' : 'mcp.literalValue')}
                disabled={disabled}
              />
            </span>
            <button
              type="button"
              className="ss-ib shrink-0"
              aria-label={removeLabel}
              onClick={() => onChange(rows.filter((x) => x.id !== r.id))}
              disabled={disabled}
            >
              <X size={16} />
            </button>
          </div>
        ))}
        <div className="ss-r !min-h-10">
          <button
            type="button"
            className="flex items-center gap-[7px] text-[13px] text-ink-2 hover:text-ink"
            onClick={() =>
              onChange([...rows, { id: crypto.randomUUID(), key: '', fromEnv: true, value: '' }])
            }
            disabled={disabled}
          >
            <Plus size={14} />
            {addLabel}
          </button>
        </div>
      </div>
      <span className="hp">{hint}</span>
    </div>
  );
}

interface Props {
  initial?: { name: string; server: MCPServer };
  /** Inherited `mcp.targets`, used when the server has none of its own. */
  defaultTargets: string[];
  existingNames: string[];
  availableTargets?: readonly string[];
  /** A root under mcp.projects: the server is saved there instead of in mcp.servers. */
  project?: string;
  /** Adds a switch that turns off a server the Agent defines globally, not a server. */
  off?: boolean;
  /** Present when adding, so the user can swap to pasting a snippet instead of filling the fields. */
  onMode?: (mode: AddMode) => void;
  /** The server is `skillshare mcp serve`: ask what to serve instead of a command. */
  serve?: boolean;
  /** Other projects' servers; when any, a tab offers to start from a copy of one. */
  copyFrom?: CopyableServer[];
  /** The projects that use this server, when it loads only in those (`global: false`). */
  users?: string[];
  /** The projects that override Pi's exposure of this global server. */
  overriders?: string[];
  /** The mcp.projects roots; given, a server that loads only in chosen projects has them ticked here. */
  roots?: string[];
  /** What a listed project does with the saved server, such as its override. */
  projectStatus?: (root: string, using: boolean) => ReactNode;
  /** Opens a listed project's MCP tab. */
  onOpenProject?: (root: string) => void;
  /** The page behind has unsaved project ticks, so opening a project waits for them too. */
  othersUnsaved?: boolean;
  /** The copy tab is open: pick a server to fill the fields with. */
  copy?: boolean;
  onClose: () => void;
  /** Gets the server as saved. */
  /** `users`: the projects that use the server after the save. */
  onSaved: (server: MCPServer, users: string[]) => void;
}

interface ServerFormProps {
  draft: ServerDraft;
  validation: ServerValidation;
  patch: DraftPatch;
  off: boolean;
  saving: boolean;
  editing: boolean;
  order: readonly string[];
  visibleTargets: Set<string>;
  isProject: boolean;
  project?: string;
  users: string[];
  overriders: string[];
  /** Saved as loading only in the projects that use it. */
  wasShared: boolean;
  /** The projects to tick, when the dialog offers them. */
  pick?: ProjectPick;
  serve: boolean;
  copyFrom: CopyableServer[];
  copy: boolean;
  /** The copied server as root and name; kept by the dialog so it survives viewing the config. */
  copied: string;
  onCopy: (key: string) => void;
  onMode: Props['onMode'];
  onSave: () => Promise<void>;
  error: string;
  /** How the server is reached, for loading its tools; absent until it has a command or URL. */
  probe?: MCPMutation;
  /** The server as the fields describe it, once complete; the Tools section previews it. */
  mutation?: MCPMutation;
  /** Whether the ticks follow the default targets; absent when the dialog does not say. */
  follows?: boolean;
  /** The default targets, for the line that names them. */
  defaultTargets: string[];
  /** Ticks the default targets and saves the server without targets of its own; absent when it cannot follow them. */
  onFollow?: () => void;
  /** The open section; kept by the dialog so it survives viewing the config. */
  section: string;
  onSection: (id: string) => void;
  /** Agents edited or added here keep their section even when their fields are cleared. */
  keptAgents: string[];
  onKeepAgent: (agent: string) => void;
}

interface ProjectPick {
  roots: string[];
  picked: string[];
  onChange: (picked: string[]) => void;
  detail?: (root: string, using: boolean) => ReactNode;
  onOpen?: (root: string) => void;
  /** Other fields have changes not saved yet. */
  locked: boolean;
}

/** Every folder through the Agents' global files, or only the projects that turn it on. */
function LoadsIn({
  shared,
  wasShared,
  users,
  overriders,
  pick,
  disabled,
  onChange,
}: {
  shared: boolean;
  wasShared: boolean;
  pick?: ProjectPick;
  users: string[];
  overriders: string[];
  disabled: boolean;
  onChange: (shared: boolean) => void;
}) {
  const t = useT();
  return (
    <div className="ss-fld">
      <span id="mcp-loads-in" className="text-[13px] font-semibold">
        {t('mcp.shared.loadsIn')}
      </span>
      {/* Two described choices, so what each one writes is read before picking. */}
      <div role="radiogroup" aria-labelledby="mcp-loads-in" className="flex flex-col gap-0.5">
        {[false, true].map((chosen) => {
          const on = shared === chosen;
          return (
            <button
              key={String(chosen)}
              type="button"
              role="radio"
              aria-checked={on}
              className={`flex gap-2.5 rounded-[var(--r-inner)] px-3 py-2.5 text-left disabled:cursor-not-allowed disabled:opacity-60 ${on ? 'bg-sunken' : ''}`}
              onClick={() => onChange(chosen)}
              disabled={disabled}
            >
              <span className={`ss-chk rad ${on ? 'on' : ''}`} />
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="text-[13px] font-semibold">
                  {t(chosen ? 'mcp.shared.chosenShort' : 'mcp.shared.everywhere')}
                </span>
                <span className="text-[13px] text-ink-2">
                  {chosen
                    ? t(pick ? 'mcp.shared.chosenPickHint' : 'mcp.shared.chosenHint')
                    : t('mcp.shared.everywhereHint')}
                </span>
              </span>
            </button>
          );
        })}
      </div>
      {shared && pick && (
        <MCPProjectPicker
          roots={pick.roots}
          saved={users}
          picked={pick.picked}
          onChange={pick.onChange}
          disabled={disabled}
          detail={pick.detail}
          onOpen={pick.onOpen}
          locked={pick.locked}
        />
      )}
      {!pick && wasShared && users.length > 0 && (
        <span className="flex flex-wrap items-center gap-1.5 text-xs text-ink-3">
          {t('mcp.shared.usedBy')}
          {users.map((root) => (
            <span dir="ltr" key={root} className="ss-tag font-mono" title={root}>
              {shortenHome(root)}
            </span>
          ))}
        </span>
      )}
      {wasShared && !shared && users.length > 0 && (
        <div className="ss-note warn">
          <span className="flex-1">
            {t(plural('mcp.shared.backToGlobal', users.length), { count: users.length })}
          </span>
        </div>
      )}
      {/* Only a global server takes a project's Pi override, and saving drops them all, ticked or not. */}
      {!wasShared && shared && overriders.length > 0 && (
        <div className="ss-note warn">
          <span className="flex-1">
            {t(plural('mcp.shared.dropsOverrides', overriders.length), {
              count: overriders.length,
              projects: overriders.map(shortenHome).join(', '),
            })}
          </span>
        </div>
      )}
    </div>
  );
}

function ServerForm({
  draft,
  validation,
  patch,
  off,
  saving,
  editing,
  order,
  visibleTargets,
  isProject,
  project,
  users,
  overriders,
  wasShared,
  pick,
  serve,
  copyFrom,
  copy,
  copied,
  onCopy,
  onMode,
  onSave,
  error,
  probe,
  mutation,
  follows,
  defaultTargets,
  onFollow,
  section,
  onSection,
  keptAgents,
  onKeepAgent,
}: ServerFormProps) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const { name, http, targets } = draft;
  const { nameError } = validation;
  const selectedTargets = new Set(targets);
  const skillTargets = useSkillTargets(serve, project);
  const served = serveSkillsTarget(validation.words) ?? '';
  const twice = serve
    ? order.filter((x) => selectedTargets.has(x) && skillTargets.synced.has(x))
    : [];
  // Options are keyed by Agent, not account: ticked Agents get a section, and any other Agent can be added.
  const accountAgents = useContext(MCPAccountAgents);
  const groups = serverSections({
    t,
    draft,
    validation,
    off,
    serve,
    isProject,
    follows,
    picked: pick && draft.shared ? pick.picked.length : undefined,
    order,
    accountAgents,
    optionAgents,
    extraAgents: keptAgents,
  });
  const items = groups.flatMap((g) => g.items);
  const ids = items.map((item) => item.id);
  const listedAgents = groups[1].items.flatMap((item) => (item.agent ? [item.agent] : []));
  // A switch-only entry has a name and targets only, so it stays one short form.
  const nav = ids.length > 2;
  const pane = useRef<HTMLDivElement>(null);
  // A section can go while open, such as Pi when it is unticked; the connection is always there.
  const shown = ids.includes(section) ? section : 'connection';
  const part = (id: string, children: ReactNode) => {
    const item = items.find((x) => x.id === id);
    if (!item) return null;
    const hidden = nav && id !== shown;
    return (
      <section
        key={id}
        aria-label={item.label}
        hidden={hidden}
        className={hidden ? undefined : 'flex flex-col gap-4'}
      >
        {children}
      </section>
    );
  };
  return (
    <form
      id="mcp-server"
      className="flex min-h-0 flex-1 flex-col"
      onSubmit={(e) => {
        e.preventDefault();
        void onSave();
      }}
    >
      {/* Pasting a snippet only makes sense for a server, not for an off switch. */}
      {onMode && !off && (
        <div className="shrink-0 border-b border-line px-[22px] pt-1 pb-3.5">
          <SegmentedControl<AddMode>
            value={serve ? 'serve' : copy ? 'copy' : 'form'}
            onChange={onMode}
            options={[
              { value: 'form', label: t('mcp.manualTab') },
              { value: 'paste', label: t('mcp.pasteTab') },
              { value: 'serve', label: 'Skillshare' },
              ...(copyFrom.length > 0 ? [{ value: 'copy' as const, label: t('mcp.copyTab') }] : []),
            ]}
          />
        </div>
      )}
      {/* With no tab strip above, a line marks where the section list starts, as the footer's does. */}
      <div
        className={`flex min-h-0 flex-col md:flex-row ${nav ? 'md:h-[600px]' : 'flex-1'} ${nav && !(onMode && !off) ? 'ruled' : ''}`}
      >
        {nav && (
          <SectionNav
            label={t('mcp.nav.label')}
            groups={groups}
            active={shown}
            onPick={(id) => {
              // The sections share one scrolling pane, so each opens at its top.
              if (pane.current) pane.current.scrollTop = 0;
              onSection(id);
            }}
          />
        )}
        <div ref={pane} className="db min-w-0 flex-1">
          {/* Saving can fail on any section, so the reason shows whichever one is open. */}
          {error && (
            <div className="ss-note bad">
              <span className="flex-1">{error}</span>
            </div>
          )}
          {part(
            'connection',
            <>
              {nav && (
                <div className="ss-fld">
                  <span className="text-[13px] font-semibold">{t('mcp.nav.connection')}</span>
                  <span className="hp">{t('mcp.nav.connectionHint')}</span>
                </div>
              )}
              {copy && (
                <Select
                  label={t('mcp.copy.which')}
                  value={copied}
                  onChange={onCopy}
                  search={{
                    placeholder: t('mcp.copy.search'),
                    empty: t('mcp.copy.noMatch'),
                    clear: t('resources.search.clear'),
                  }}
                  options={[
                    { value: '', label: t('mcp.copy.pick') },
                    // Every folder is in the label, so search finds a shared server by any of them; the count stays visible when it is cut off.
                    ...copyFrom.map((c) => ({
                      value: copyKey(c),
                      label: `${c.name} · ${c.roots.map((root) => isolatedPath(shortenHome(root))).join(', ')}`,
                      trailing:
                        c.roots.length > 1
                          ? t(plural('mcp.copy.projects', c.roots.length), {
                              count: c.roots.length,
                            })
                          : undefined,
                    })),
                  ]}
                  disabled={saving}
                />
              )}
              {off && (
                <div className="ss-note inf">
                  <span className="flex-1">{t('mcp.offHint')}</span>
                </div>
              )}
              {serve && <p className="m-0 text-[13px] text-ink-2">{t('mcp.serve.intro')}</p>}
              <div className={serve ? 'grid grid-cols-2 gap-3.5' : 'contents'}>
                <div className="ss-fld">
                  <label htmlFor="mcp-name">{off ? t('mcp.offName') : t('mcp.name')}</label>
                  <span className={`ss-inp ${nameError ? 'err' : ''}`}>
                    <input
                      id="mcp-name"
                      autoFocus={!editing}
                      value={name}
                      onChange={(e) => patch({ name: e.target.value })}
                      placeholder="github"
                      disabled={editing || saving}
                    />
                  </span>
                  {nameError && <span className="hp !text-bad">{nameError}</span>}
                </div>
                {serve && (
                  <Select
                    label={t('mcp.serve.which')}
                    value={served}
                    // An edited command keeps its own -p; the dashboard scope only decides for a new one.
                    onChange={(v) =>
                      patch({
                        command: serveSkillsCommand(
                          v,
                          isProjectMode ||
                            validation.words.some((w) => w === '-p' || w === '--project'),
                        ),
                      })
                    }
                    options={[
                      { value: '', label: t('mcp.serve.all') },
                      ...[...new Set([...skillTargets.names, ...(served ? [served] : [])])].map(
                        (x) => ({
                          value: x,
                          label: t('mcp.serve.like', { name: x }),
                        }),
                      ),
                    ]}
                    disabled={saving}
                  />
                )}
              </div>
              {!off && !serve && <ConnectionFields draft={draft} patch={patch} saving={saving} />}
              {serve && (
                <div className="ss-fld">
                  <span className="text-[13px] font-semibold">{t('mcp.serve.runs')}</span>
                  <span className="ss-inp font-mono !bg-sunken">
                    <SquareTerminal size={15} className="shrink-0 text-ink-3" />
                    <code>{draft.command}</code>
                  </span>
                  <span className="hp">{t('mcp.serve.runsHint')}</span>
                </div>
              )}
            </>,
          )}
          {part(
            'scope',
            <LoadsIn
              shared={draft.shared}
              wasShared={wasShared}
              users={users}
              overriders={overriders}
              pick={pick}
              disabled={saving}
              onChange={(shared) => patch({ shared })}
            />,
          )}
          {/* A switch-only entry only turns a server off, so it has no tools to choose; skillshare mcp serve offers none. */}
          {part(
            'tools',
            <ToolPolicyFields
              tools={draft.tools}
              onChange={(tools) => patch({ tools })}
              error={validation.toolsError}
              disabled={saving}
              probe={probe}
              mutation={mutation}
            />,
          )}
          {part(
            'targets',
            <>
              <div className="ss-fld">
                <div className="flex min-h-6 items-center gap-2">
                  <span className="text-[13px] font-semibold">
                    {off ? t('mcp.offTargets') : t('mcp.targets')}
                  </span>
                  {follows === true && <span className="ss-tag">{t('mcp.usesDefaults')}</span>}
                  {follows === false && (
                    <>
                      <span className="ss-tag">{t('mcp.custom')}</span>
                      {onFollow && (
                        <Button
                          variant="link"
                          className="min-h-6 !text-xs"
                          onClick={onFollow}
                          disabled={saving}
                        >
                          {t('mcp.inherit.action')}
                        </Button>
                      )}
                    </>
                  )}
                </div>
                {follows !== undefined && targets.length > 0 && (
                  <span className="hp">
                    {follows
                      ? t('mcp.usesDefaultsHint', {
                          targets: defaultTargets.map(targetLabel).join(', '),
                        })
                      : t('mcp.customHint')}
                  </span>
                )}
                {draft.shared && !off && !isProject && (
                  <span className="hp">{t('mcp.shared.targetsHint')}</span>
                )}
                {/* Columns, so a long list of Agents reads down as well as across. */}
                <div className="grid grid-cols-2 gap-x-5 gap-y-3 sm:grid-cols-3">
                  {order
                    .filter((target) => visibleTargets.has(target))
                    .map((target) => {
                      const on = selectedTargets.has(target);
                      return (
                        <button
                          key={target}
                          type="button"
                          role="checkbox"
                          aria-checked={on}
                          className={`ss-tgl ${on ? 'on' : ''}`}
                          onClick={() =>
                            patch({
                              targets: selectedTargets.has(target)
                                ? targets.filter((x) => x !== target)
                                : [...targets, target],
                            })
                          }
                          disabled={saving || (target === 'claude-desktop' && http && !on)}
                        >
                          <span className="ic">
                            <AgentIcon target={target} size={20} />
                            <i>
                              <Check size={9} strokeWidth={3.5} />
                            </i>
                          </span>
                          {targetLabel(target)}
                          {target === 'claude-desktop' && <span className="ss-tag">stdio</span>}
                          {serve && skillTargets.synced.has(target) && (
                            <span className="ss-tag">{t('mcp.serve.synced')}</span>
                          )}
                        </button>
                      );
                    })}
                </div>
              </div>
              {twice.length > 0 && (
                <div className="ss-note warn">
                  <span className="flex-1">
                    {t('mcp.serve.twice', { names: twice.map(targetLabel).join(', ') })}
                  </span>
                </div>
              )}
            </>,
          )}
          {part(
            'pi',
            <PiSettingsFields
              optionsText={draft.piOptions}
              options={validation.options}
              optionsError={validation.optionsError}
              onOptions={(piOptions) => {
                // Clearing the settings of an unticked Pi to retype them must not close its section.
                onKeepAgent('pi');
                patch({ piOptions });
              }}
              disabled={saving}
              project={isProject}
              toolsSet={hasToolPolicy(draft.tools)}
            />,
          )}
          {listedAgents
            .filter((agent) => agent !== 'pi')
            .map((agent) =>
              part(
                agentSection(agent),
                <AgentOptionsFields
                  agent={agent}
                  text={draft.agentOptions[agent] ?? ''}
                  ticked={draft.targets.some((x) => (accountAgents[x] ?? x) === agent)}
                  onChange={(text) => {
                    // Clearing the fields to retype them must not close the section.
                    onKeepAgent(agent);
                    patch({ agentOptions: { ...draft.agentOptions, [agent]: text } });
                  }}
                  disabled={saving}
                />,
              ),
            )}
        </div>
      </div>
    </form>
  );
}

/** How the server starts: one field for a command or a URL, which decides the transport. */
function ConnectionFields({
  draft,
  patch,
  saving,
}: Pick<ServerFormProps, 'draft' | 'patch' | 'saving'>) {
  const t = useT();
  const { http, url, tokenEnv, command, headers, env } = draft;
  const reach = http ? url : command;
  return (
    <>
      <div className="ss-fld">
        <label htmlFor="mcp-reach">{t('mcp.reach')}</label>
        <span className="ss-inp font-mono">
          {http ? (
            <Link2 size={15} className="shrink-0 text-ink-3" />
          ) : (
            <SquareTerminal size={15} className="shrink-0 text-ink-3" />
          )}
          <input
            id="mcp-reach"
            value={reach}
            onChange={(e) => {
              const value = e.target.value;
              patch(isURL(value) ? { http: true, url: value } : { http: false, command: value });
            }}
            placeholder="npx -y @modelcontextprotocol/server-github"
            disabled={saving}
          />
          {reach.trim() && (
            <span className="ss-tag shrink-0 font-sans">{http ? 'streamable-http' : 'stdio'}</span>
          )}
        </span>
        <span className="hp">{t('mcp.reachHint')}</span>
      </div>
      {http ? (
        <>
          <div className="ss-fld">
            <label htmlFor="mcp-token">{t('mcp.tokenEnv')}</label>
            <span className="ss-inp font-mono">
              <KeyRound size={15} className="shrink-0 text-ink-3" />
              <input
                id="mcp-token"
                value={tokenEnv}
                onChange={(e) => patch({ tokenEnv: e.target.value })}
                placeholder="DOCS_API_KEY"
                disabled={saving}
              />
            </span>
            <span className="hp">{t('mcp.tokenEnvHint')}</span>
          </div>
          <ValueRows
            label={t('mcp.headers')}
            hint={t('mcp.headersHint')}
            keyLabel={t('mcp.headerName')}
            keyPlaceholder="X-Api-Key"
            addLabel={t('mcp.addHeader')}
            removeLabel={t('mcp.removeHeader')}
            rows={headers}
            onChange={(headers) => patch({ headers })}
            disabled={saving}
          />
        </>
      ) : (
        <ValueRows
          label={t('mcp.environment')}
          hint={t('mcp.environmentHint')}
          keyLabel={t('mcp.envName')}
          keyPlaceholder="API_KEY"
          addLabel={t('mcp.addVariable')}
          removeLabel={t('mcp.removeVariable')}
          rows={env}
          onChange={(env) => patch({ env })}
          disabled={saving}
        />
      )}
    </>
  );
}

function ServerFooter({
  targets,
  off,
  complete,
  canSave,
  saving,
  onView,
  onClose,
}: {
  targets: string[];
  off: boolean;
  complete: boolean;
  canSave: boolean;
  saving: boolean;
  onView: () => void;
  onClose: () => void;
}) {
  const t = useT();
  return (
    <div className="df">
      <span className="flex-1 text-[13px]">
        {targets.length === 0 ? (
          off ? (
            <span className="ss-st warn">{t('mcp.pickTarget')}</span>
          ) : (
            <span className="text-ink-2">{t('mcp.noTargetsNote')}</span>
          )
        ) : (
          <span className="text-ink-2">
            {t(plural('mcp.writes', targets.length), { count: targets.length })}
            {complete && (
              <button type="button" className="ss-more ml-1.5" onClick={() => onView()}>
                {t('mcp.viewConfigShort')}
              </button>
            )}
          </span>
        )}
      </span>
      <Button variant="ghost" onClick={onClose} disabled={saving}>
        {t('common.cancel')}
      </Button>
      <Button
        type="submit"
        form="mcp-server"
        variant="primary"
        loading={saving}
        disabled={!canSave}
      >
        {t('common.save')}
      </Button>
    </div>
  );
}

/** Add or edit one source server. Saving only changes the source; Sync writes the config files. */
export default function MCPServerDialog({
  initial,
  defaultTargets,
  existingNames,
  availableTargets: offered,
  project,
  off: offKind = false,
  onMode,
  serve = false,
  copyFrom = [],
  copy = false,
  users = [],
  overriders = [],
  roots,
  projectStatus,
  onOpenProject,
  othersUnsaved = false,
  onClose,
  onSaved,
}: Props) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const order = useContext(MCPTargetOrder);
  const availableTargets = offered ?? order;
  const server = initial?.server;
  // The entry point already chose which kind of entry this is, so the dialog never asks again.
  const off = initial ? Boolean(server?.disabled) : offKind;
  const offTargets = mcpOffTargets;
  const isProject = Boolean(project) || isProjectMode;
  const [draft, setDraft] = useState(() => {
    const start = initialServerDraft(server, initial?.name ?? '', defaultTargets, off);
    // Only a project-mode dashboard serves with -p; a root under mcp.projects is served from the global config.
    return serve && !server
      ? { ...start, name: 'skillshare', command: serveSkillsCommand('', isProjectMode) }
      : start;
  });
  // The fields as the dialog opened, so leaving for a project's page can wait for a save.
  const [pristine] = useState(draft);
  const edited = JSON.stringify(draft) !== JSON.stringify(pristine);
  const patch: DraftPatch = (change) => setDraft((prev) => ({ ...prev, ...change }));
  const { http, url, tokenEnv, headers, env, targets } = draft;
  const [viewing, setViewing] = useState(false);
  // The view keeps the form's height, so the dialog does not jump between the two.
  const [viewHeight, setViewHeight] = useState<number>();
  // Saved without targets of its own: it keeps following the defaults while its ticks match them.
  const [follow, setFollow] = useState(!server?.targets);
  const follows = keepsFollowing(follow, targets, defaultTargets, off);
  // Not said for a switch-only entry, which keeps its list, or a server shared by projects.
  const saysMode =
    !off &&
    !(draft.shared && !isProject) &&
    defaultTargets.some((x) => availableTargets.includes(x));
  const [section, setSection] = useState('connection');
  const [keptAgents, setKeptAgents] = useState<string[]>([]);
  const [copied, setCopied] = useState('');
  const copyServer = (key: string) => {
    setCopied(key);
    const from = copyFrom.find((c) => copyKey(c) === key);
    if (from) setDraft(initialServerDraft(from.server, from.name, defaultTargets, false));
    // A copy leaves the other project's targets behind, so it follows this one's.
    setFollow(true);
  };
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [picked, setPicked] = useState(users);
  const { requestClose, confirmation } = useDraftClose(onClose, { edited, follow, picked });
  const validation = validateServerDraft(draft, off, Boolean(initial), existingNames, t);
  const { trimmed, words, options, agentOptions, title } = validation;
  const canSave = validation.canSave && !saving;
  const visibleTargets = new Set(
    [...availableTargets, ...targets].filter((x) => !off || offTargets.includes(x)),
  );

  /** How the server is reached, as the fields describe it right now. */
  const connection = (): MCPServer => {
    const [cmd, ...args] = words;
    const next: MCPServer = http
      ? {
          url: url.trim(),
          ...(tokenEnv.trim() && { bearerToken: { fromEnv: tokenEnv.trim() } }),
          ...(headers.some((r) => r.key.trim()) && { headers: valueMap(headers) }),
        }
      : {
          command: cmd,
          ...(args.length > 0 && { args }),
          ...(env.some((r) => r.key.trim()) && { env: valueMap(env) }),
        };
    const transport = http ? 'streamable-http' : 'stdio';
    if (server?.transport === transport) next.transport = transport;
    return next;
  };
  /** The server as the fields describe it right now. */
  const build = (): MCPServer => {
    if (off) return { disabled: true };
    const next = connection();
    if (options.value && Object.keys(options.value).length > 0) next.piOptions = options.value;
    if (Object.keys(agentOptions).length > 0) next.options = agentOptions;
    const tools = cleanToolPolicy(draft.tools);
    if (tools) next.tools = tools;
    // Only the global list can choose. An edit that leaves it out keeps what was saved,
    // so switching back to every project says so.
    if (!isProject && (draft.shared || server?.global === false)) next.global = !draft.shared;
    return next;
  };
  const ordered = order.filter((x) => targets.includes(x));
  const complete = validation.complete && ordered.length > 0;
  const mutation = { project, name: trimmed, server: { ...build(), targets: ordered } };
  const probe =
    !off && (http ? url.trim() : words.length > 0) ? { project, server: connection() } : undefined;

  const save = async () => {
    if (!canSave) return;
    const next = build();
    if (!follows) next.targets = ordered;
    setSaving(true);
    setError('');
    try {
      const saved = { project, name: trimmed, server: next, replace: Boolean(initial) };
      // The server comes first, so a new one exists for the projects that turn it on.
      const using = roots && !isProject && draft.shared ? usingChanges(trimmed, users, picked) : [];
      await (using.length > 0 ? mcpApi.saveBatch([saved, ...using]) : mcpApi.save(saved));
      onSaved(next, picked);
    } catch (e) {
      setError(describeError(t, (e as Error).message));
      setSaving(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={requestClose}
      padding="none"
      preventClose={saving}
      ariaLabel={title}
      maxWidth="6xl"
    >
      <DialogHeader
        title={viewing ? t('mcp.viewConfig') : title}
        onClose={requestClose}
        closeDisabled={saving}
      />
      {/* The view takes the whole body, so a long file has room; the fields live in state and come back as they were. */}
      {viewing ? (
        <div className="db" style={viewHeight ? { height: viewHeight } : undefined}>
          <MCPConfigView mutation={mutation} fill={Boolean(viewHeight)} />
        </div>
      ) : (
        <ServerForm
          draft={draft}
          validation={validation}
          patch={patch}
          off={off}
          saving={saving}
          editing={Boolean(initial)}
          order={order}
          visibleTargets={visibleTargets}
          isProject={isProject}
          project={project}
          users={users}
          overriders={overriders}
          wasShared={server?.global === false}
          pick={
            roots && {
              roots,
              picked,
              onChange: setPicked,
              detail: projectStatus,
              onOpen: onOpenProject,
              locked: edited || othersUnsaved,
            }
          }
          serve={serve}
          copyFrom={copyFrom}
          copy={copy}
          copied={copied}
          onCopy={copyServer}
          onMode={onMode}
          onSave={save}
          error={error}
          probe={probe}
          mutation={complete ? mutation : undefined}
          follows={saysMode ? follows : undefined}
          defaultTargets={defaultTargets}
          onFollow={
            defaultsTakeServer(defaultTargets, http)
              ? () => {
                  patch({ targets: defaultTargets });
                  setFollow(true);
                }
              : undefined
          }
          section={section}
          onSection={setSection}
          keptAgents={keptAgents}
          onKeepAgent={(agent) =>
            setKeptAgents((prev) => (prev.includes(agent) ? prev : [...prev, agent]))
          }
        />
      )}
      {viewing ? (
        <div className="df">
          {viewHeight ? <MCPConfigHint /> : null}
          <Button variant="secondary" onClick={() => setViewing(false)}>
            {t('common.back')}
          </Button>
        </div>
      ) : (
        <ServerFooter
          targets={targets}
          off={off}
          complete={complete}
          canSave={canSave}
          saving={saving}
          onView={() => {
            // Only the section layout's set height, from md up, is kept; a short form's or a phone's view keeps its own.
            const form = document.getElementById('mcp-server');
            const set =
              form?.querySelector('.ss-secnav') &&
              window.matchMedia?.('(min-width: 768px)').matches;
            setViewHeight(set && form ? form.offsetHeight : undefined);
            setViewing(true);
          }}
          onClose={requestClose}
        />
      )}
      {confirmation}
    </DialogShell>
  );
}
