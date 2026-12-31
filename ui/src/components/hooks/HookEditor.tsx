/** The full editor: every field of every Agent, as a page of the window hooks are made in. */
import { useId, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Copy, Plus } from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import type { HookEntry, HookUnmanaged } from '../../api/hooks';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import EmptyState from '../EmptyState';
import { TabButton } from '../Tabs';
import TabStrip from '../TabStrip';
import { useSaveShortcut } from '../instructions/useSaveShortcut';
import HookBindingEditor from './HookBindingEditor';
import { AgentToggle, Block, Naming } from './HookComposerParts';
import { HookSyncDialog, LeaveDialog, SaveButtons, SyncFiles, useHookSave } from './HookSave';
import type { Leaving } from './HookSave';
import { HookPage } from './HookWindow';
import { useScopeAgents } from './useScopeAgents';
import {
  asSaved,
  agentOfKey,
  bindingInvalid,
  bindingToDraft,
  boundAgents,
  checkBinding,
  draftToBinding,
  emptyBinding,
  isCodeAgent,
  keyLabel,
  rootName,
  typedIn,
} from './hooksView';
import type { BindingDraft } from './hooksView';
import {
  catalogEvent,
  catalogQuery,
  codeTemplate,
  copyDraft,
  draftEmpty,
  draftRows,
  eventDescription,
} from './hookCatalog';
import type { HookCatalog } from './hookCatalog';
import { nameProblem, slug } from './hookDraft';

interface Props {
  initial?: { name: string; entry: HookEntry };
  existingNames: string[];
  /** A root under hooks.projects: the hook is saved there instead of in the global source. */
  project?: string;
  /** Agents Skillshare can manage hooks for; defaults to all of them. */
  agents?: readonly string[];
  accounts?: Record<string, string>;
  /** Native hooks Skillshare does not manage, marked as untouched in the preview. */
  unmanaged?: HookUnmanaged[];
  /** The Agent a new hook starts on. */
  agent?: string;
  /** Where the page sits among the window's steps; see `HookPage`. */
  depth: number;
  move: string;
  onClose: () => void;
  onBack?: () => void;
  /** `synced` when the save also wrote the Agents' files. */
  onSaved: (synced: boolean, name: string, project?: string) => void;
}

/** The filled command Agent a new one can copy from: the first one, in display order. */
const copySource = (
  order: string[],
  agent: string,
  draftOf: (a: string) => BindingDraft,
  agentOf: (key: string) => string,
) =>
  isCodeAgent(agentOf(agent)) || agent === 'git'
    ? undefined
    : order.find(
        (a) =>
          a !== agent &&
          a !== 'git' &&
          !isCodeAgent(agentOf(a)) &&
          !draftEmpty(agentOf(a), draftOf(a)) &&
          (draftRows(draftOf(a))?.length ?? 0) > 0,
      );

/** Agents that load code have no fields to fill in, so they start on their own template. */
const freshBinding = (agent: string): BindingDraft => ({
  ...emptyBinding(agent),
  ...(isCodeAgent(agent) && { code: codeTemplate(agent) }),
});

export default function HookEditor({
  initial,
  existingNames,
  project,
  agents,
  accounts: configuredAccounts = {},
  unmanaged = [],
  agent: preferred,
  depth,
  move,
  onClose,
  onBack,
  onSaved,
}: Props) {
  const t = useT();
  const accounts = project ? {} : configuredAccounts;
  const agentOf = (key: string) => agentOfKey(accounts, key);
  const labelOf = (key: string) => keyLabel(accounts, key);
  const offered = useScopeAgents(project);
  const picker = (agents ?? offered).flatMap((agent) => [
    agent,
    ...Object.keys(accounts)
      .filter((key) => accounts[key] === agent)
      .sort(),
  ]);
  const editing = Boolean(initial);
  const { data: catalog } = useQuery<HookCatalog>(catalogQuery);
  const inventory = useQuery({ queryKey: queryKeys.hooks, queryFn: () => hooksApi.list() });
  const [name, setName] = useState(initial?.name ?? '');
  // Until a name is typed, it follows the command.
  const [named, setNamed] = useState(editing);
  const [note, setNote] = useState(initial?.entry.description ?? '');
  // An unticked Agent keeps its draft for when it is ticked again.
  const [drafts, setDrafts] = useState<Record<string, BindingDraft>>(() => {
    if (initial)
      return Object.fromEntries(
        boundAgents(initial.entry, accounts).map((a) => [
          a,
          bindingToDraft(agentOf(a), initial.entry.bindings[a] ?? initial.entry.bindings.factory),
        ]),
      );
    const first = [preferred, 'claude', ...picker].find((a) => a && picker.includes(a));
    return first ? { [first]: freshBinding(agentOf(first)) } : {};
  });
  const [selected, setSelected] = useState<string[]>(() => Object.keys(drafts));
  const [open, setOpen] = useState('');
  // Agents whose fields were chosen over copying another Agent's.
  const [started, setStarted] = useState<string[]>([]);
  const [dropped, setDropped] = useState<string[]>([]);
  const [miss, setMiss] = useState<'agent' | 'gone' | 'binding' | 'name' | null>(null);
  const [quit, setQuit] = useState<Leaving | null>(null);
  const [modeHost, setModeHost] = useState<HTMLElement | null>(null);

  const trimmed = name.trim();
  const order = picker.filter((a) => selected.includes(a));
  // An Agent unticked while it was open leaves for the first one.
  const current = order.includes(open) ? open : order[0];
  const draftOf = (agent: string) => drafts[agent];
  const checks = Object.fromEntries(order.map((a) => [a, checkBinding(agentOf(a), draftOf(a))]));
  const empty = (a: string) => draftEmpty(agentOf(a), draftOf(a));
  const problem = editing
    ? undefined
    : nameProblem({ kind: order.includes('git') ? 'git' : 'talk', name: trimmed }, existingNames);

  // Bindings of Agents not set up here (an account since removed) have no fields, but stay until unticked.
  const unlisted = Object.keys(initial?.entry.bindings ?? {}).filter(
    (key) => !picker.includes(key === 'factory' ? 'droid' : key),
  );
  const kept = unlisted.filter((key) => !dropped.includes(key));
  const entry = (): HookEntry => ({
    ...(note.trim() && { description: note.trim() }),
    ...(initial?.entry.enabled === false && { enabled: false }),
    bindings: {
      ...Object.fromEntries(kept.map((key) => [key, initial!.entry.bindings[key]])),
      ...Object.fromEntries(order.map((a) => [a, draftToBinding(agentOf(a), draftOf(a))])),
    },
  });
  // What the page holds, to tell an edit from an untouched page.
  const snapshot = asSaved([named && trimmed, entry()]);
  const typed = Object.fromEntries(
    Object.keys(drafts).map((a) => [a, typedIn(agentOf(a), drafts[a])]),
  );
  const [first] = useState({ snapshot, typed });
  // A half-written binding saves as nothing, and an unticked Agent not at all; both still hold text.
  const dirty =
    snapshot !== first.snapshot ||
    Object.keys(typed).some(
      (a) => typed[a] !== (first.typed[a] ?? typedIn(agentOf(a), freshBinding(agentOf(a)))),
    );

  const root = useRef<HTMLDivElement>(null);
  const ready = () => {
    const bad = order.find((a) => bindingInvalid(checks[a]));
    // A saved hook may lose its last Agent, which takes it out of the files; a new one has to run somewhere.
    if (!editing && !order.length) {
      setMiss('agent');
      return false;
    }
    // The server refuses these, so nothing of the hook would be saved.
    if (kept.length) {
      setMiss('gone');
      setTimeout(() => root.current?.querySelector<HTMLElement>('[data-f="gone"] button')?.focus());
      return false;
    }
    if (!bad && !problem) return true;
    if (bad) setOpen(bad);
    setMiss(bad ? 'binding' : 'name');
    // An empty one is told to say what to run; another goes to the field that is wrong.
    const at = !bad
      ? '[data-f="name"]'
      : empty(bad)
        ? '.hc-bind :is(textarea, .cm-content)'
        : '.hc-bind :is(button.err, .err input, [class~="!border-bad"] .cm-content, [data-f="file"][aria-invalid])';
    setTimeout(() => root.current?.querySelector<HTMLElement>(at)?.focus());
    return false;
  };
  const it = useHookSave({
    mutation: (replace) => ({
      ...(project && { project }),
      name: trimmed,
      entry: entry(),
      ...(replace && { replace: true }),
    }),
    ready,
    onSaved: (synced, saved) => onSaved(synced, saved, project),
  });
  useSaveShortcut(() => !it.plan && (dirty || !editing) && it.save(), true, root);
  const touched = () => {
    setMiss(null);
    it.setError('');
  };

  const toggle = (agent: string) => {
    touched();
    if (selected.includes(agent)) return setSelected(selected.filter((x) => x !== agent));
    setSelected([...selected, agent]);
    if (!drafts[agent]) setDrafts({ ...drafts, [agent]: freshBinding(agentOf(agent)) });
    setOpen(agent);
  };
  const setDraft = (agent: string, d: BindingDraft) => {
    touched();
    setDrafts((prev) => ({ ...prev, [agent]: d }));
    if (!named && agent === order[0])
      setName(slug(d.rows.find((r) => r.command.trim())?.command ?? '', existingNames));
  };
  const leave = (to: Leaving) =>
    it.saving ? undefined : dirty ? setQuit(to) : to === 'back' ? onBack?.() : onClose();

  const copyFrom =
    current && empty(current) && !started.includes(current)
      ? copySource(order, current, draftOf, agentOf)
      : undefined;
  // Keep the panel stable while the catalog loads; only offer copy once it can be checked.
  const copy =
    copyFrom && catalog?.[agentOf(current)]
      ? copyDraft(catalog, agentOf(copyFrom), agentOf(current), draftOf(copyFrom))
      : undefined;
  const copyWarningId = useId();

  /** Another ticked Agent already says what to run: offer it before the empty fields. */
  const offer = (from: string) => {
    const { notes, sourceEvents, droppedMatchers } = copy ?? {
      notes: [],
      sourceEvents: [],
      droppedMatchers: [],
    };
    const dropsFilters = droppedMatchers.length > 0;
    // Some events with no close match must be picked by hand; the line says so instead of promising the closest.
    const noClose = notes.filter((n) => n.kind === 'none').length;
    const copyNote =
      notes.length === 0
        ? 'hooks.emptyTarget.same'
        : noClose === 0
          ? 'hooks.emptyTarget.differs'
          : noClose === notes.length
            ? 'hooks.emptyTarget.none'
            : 'hooks.emptyTarget.partial';
    const agent = labelOf(current);
    return (
      <>
        <div className="flex flex-col items-center gap-3 rounded-[var(--r-inner)] bg-sunken px-6 py-8 text-center">
          <h3 className="text-[15px] font-semibold">{t('hooks.emptyTarget.title', { agent })}</h3>
          {dropsFilters ? (
            <p id={copyWarningId} className="ss-note warn">
              {t('hooks.emptyTarget.dropsFilters', {
                agent,
                events: droppedMatchers.join(', '),
                from: labelOf(from),
              })}
            </p>
          ) : (
            <p className="max-w-[560px] text-[13px] text-ink-2">
              {copy
                ? t(copyNote, { from: labelOf(from), agent, events: sourceEvents.join(', ') })
                : t('hooks.emptyTarget.scratch', { agent })}
            </p>
          )}
          <div className="flex flex-wrap justify-center gap-2">
            {copy && (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  setDraft(current, copy.draft);
                  setStarted((prev) => [...prev, current]);
                }}
                aria-describedby={dropsFilters ? copyWarningId : undefined}
              >
                <Copy size={14} />
                {dropsFilters
                  ? t('hooks.copyWithoutFilters')
                  : t('hooks.copyFrom', { agent: labelOf(from) })}
              </Button>
            )}
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setStarted((prev) => [...prev, current])}
            >
              <Plus size={14} />
              {t('hooks.startFresh')}
            </Button>
          </div>
        </div>
        {notes.map((n) => (
          <p key={n.from} className="text-[13px] text-ink-2">
            {n.kind === 'closest'
              ? t('hooks.copyNote.closest', {
                  agent,
                  event: n.from,
                  closest: n.to,
                  description: eventDescription(
                    t,
                    agentOf(current),
                    n.to,
                    catalogEvent(catalog, agentOf(current), n.to)?.description ?? '',
                  ),
                  from: labelOf(from),
                })
              : t('hooks.copyNote.none', { agent, event: n.from, from: labelOf(from) })}
          </p>
        ))}
      </>
    );
  };

  const paths = (project ? inventory.data?.projectPaths?.[project] : inventory.data?.paths) ?? {};
  const kind = current === 'git' ? 'git' : isCodeAgent(agentOf(current ?? '')) ? 'code' : 'talk';

  return (
    <HookPage
      ref={root}
      title={note || (editing ? name : t('hooks.compose.way.full.title'))}
      tag={project && rootName(project)}
      depth={depth}
      move={move}
      busy={it.saving}
      onClose={() => leave('out')}
      onBack={() => leave(onBack ? 'back' : 'out')}
      footer={
        <>
          <span className="hc-files">
            <SyncFiles agents={order} paths={paths} agentOf={agentOf} />
          </span>
          <SaveButtons it={it} unchanged={editing && !dirty} />
        </>
      }
      over={
        <>
          <LeaveDialog
            to={quit}
            title={t(editing ? 'hooks.compose.quit.edit' : 'hooks.compose.quit.new')}
            message={t('hooks.compose.quit.filled')}
            onStay={() => setQuit(null)}
            onLeave={(to) => (to === 'back' ? onBack?.() : onClose())}
          />
          <HookSyncDialog it={it} name={trimmed} project={project} unmanaged={unmanaged} />
        </>
      }
    >
      <div className="ss-pair hc-body">
        <section className="l hc-paste hc-bind" aria-label={current && labelOf(current)}>
          {current ? (
            <>
              <div className={order.length > 1 ? 'ss-tabbar' : 'flex min-h-8 items-center gap-4'}>
                {order.length > 1 ? (
                  <TabStrip active={current}>
                    {order.map((a) => (
                      <TabButton
                        key={a}
                        on={a === current}
                        onClick={() => {
                          setMiss(null);
                          setOpen(a);
                        }}
                      >
                        <AgentIcon target={agentOf(a)} size={16} />
                        {labelOf(a)}
                        {/* The open one is being filled in, so only the others say what they lack. */}
                        {a !== current && bindingInvalid(checks[a]) && (
                          <small className={empty(a) ? 'text-ink-3' : 'text-bad'}>
                            {t(empty(a) ? 'hooks.tabUnfilled' : 'hooks.tabInvalid')}
                          </small>
                        )}
                      </TabButton>
                    ))}
                  </TabStrip>
                ) : (
                  <h2 className="flex flex-1 items-center gap-2 text-[15px] font-semibold">
                    <AgentIcon target={agentOf(current)} size={18} />
                    {labelOf(current)}
                  </h2>
                )}
                <span ref={setModeHost} className="shrink-0 empty:hidden" />
              </div>
              {miss === 'binding' && (
                <p role="alert" className="text-[13px] text-bad">
                  {empty(current)
                    ? t(
                        kind === 'code'
                          ? 'hooks.compose.codeMissing'
                          : 'hooks.compose.commandMissing',
                      )
                    : t('hooks.incomplete', { agents: labelOf(current) })}
                </p>
              )}
              {copyFrom ? (
                offer(copyFrom)
              ) : (
                <HookBindingEditor
                  key={current}
                  agent={agentOf(current)}
                  name={trimmed}
                  draft={draftOf(current)}
                  check={checks[current]}
                  catalog={catalog}
                  onChange={(d) => setDraft(current, d)}
                  disabled={it.saving}
                  modeHost={modeHost}
                />
              )}
            </>
          ) : (
            <EmptyState className="m-auto" description={t('hooks.noAgentsNote')} />
          )}
        </section>
        <div className="r">
          <Block title={t('hooks.compose.which')}>
            <div
              className="flex flex-wrap gap-x-6 gap-y-1"
              role="group"
              aria-label={t('hooks.compose.which')}
            >
              {picker.map((a) => (
                <AgentToggle
                  key={a}
                  agent={agentOf(a)}
                  label={labelOf(a)}
                  on={selected.includes(a)}
                  onToggle={() => toggle(a)}
                />
              ))}
              {unlisted.length > 0 && (
                <span className="contents" data-f="gone">
                  {unlisted.map((key) => (
                    <AgentToggle
                      key={key}
                      agent={key}
                      label={key}
                      on={kept.includes(key)}
                      onToggle={() => {
                        touched();
                        setDropped(
                          kept.includes(key) ? [...dropped, key] : dropped.filter((x) => x !== key),
                        );
                      }}
                    />
                  ))}
                </span>
              )}
            </div>
            {kept.length > 0 && (
              <p
                role={miss === 'gone' ? 'alert' : undefined}
                className={`text-[13px] ${miss === 'gone' ? 'text-bad' : 'text-warn'}`}
              >
                {t('hooks.agentGone', { agents: kept.join(', ') })}
              </p>
            )}
            {miss === 'agent' && (
              <p role="alert" className="text-[13px] text-bad">
                {t('hooks.compose.agentMissing')}
              </p>
            )}
          </Block>
          <Naming
            note={note}
            onNote={(text) => {
              touched();
              setNote(text);
            }}
            placeholder={t(`hooks.compose.noteHint.${kind}`)}
            name={name}
            problem={trimmed || miss === 'name' ? problem : undefined}
            typing={!editing}
            onName={(text) => {
              touched();
              setNamed(true);
              setName(text);
            }}
          />
          {it.error && !it.plan && (
            <p
              role="alert"
              className="px-[22px] pb-5 text-[13px] text-bad [overflow-wrap:anywhere]"
            >
              {it.error}
            </p>
          )}
        </div>
      </div>
    </HookPage>
  );
}
