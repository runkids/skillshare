import { useId, useLayoutEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Check, Copy, Plus, RefreshCw } from 'lucide-react';
import { hookAgents, hooksApi } from '../../api/hooks';
import type { HookEntry, HookMutation, HookPreview, HookUnmanaged } from '../../api/hooks';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import { Checkbox } from '../Input';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SectionNav from '../SectionNav';
import { useSaveShortcut } from '../instructions/useSaveShortcut';
import HookBindingEditor from './HookBindingEditor';
import HooksPreview from './HooksPreview';
import { hookSections, targetSection } from './hookSections';
import {
  HOOK_NAME,
  bindingInvalid,
  bindingToDraft,
  boundAgents,
  checkBinding,
  draftToBinding,
  emptyBinding,
  agentOfKey,
  keyLabel,
  isCodeAgent,
  rootPlan,
  writes,
} from './hooksView';
import type { BindingDraft } from './hooksView';
import {
  catalogEvent,
  codeTemplate,
  copyDraft,
  draftEmpty,
  draftRows,
  eventDescription,
} from './hookCatalog';
import type { HookCatalog } from './hookCatalog';

interface Props {
  initial?: { name: string; entry: HookEntry };
  existingNames: string[];
  /** A root under hooks.projects: the hook is saved there instead of in the global source. */
  project?: string;
  /** Targets Skillshare can manage hooks for; defaults to all of them. */
  agents?: readonly string[];
  accounts?: Record<string, string>;
  /** Native hooks Skillshare does not manage, marked as untouched in the preview. */
  unmanaged?: HookUnmanaged[];
  onClose: () => void;
  /** `synced` when the save also wrote the target files. */
  onSaved: (synced: boolean) => void;
}

const catalogQuery = {
  queryKey: queryKeys.hooksCatalog,
  queryFn: () => hooksApi.catalog(),
  staleTime: Infinity,
};

/** The filled command target a new target can copy from: the first one, in display order. */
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

/** Add or edit one source hook. Saving only changes the source; Sync writes the native files. */
export default function HookDialog({
  initial,
  existingNames,
  project,
  agents = hookAgents,
  accounts: configuredAccounts = {},
  unmanaged = [],
  onClose,
  onSaved,
}: Props) {
  const t = useT();
  const accounts = project ? {} : configuredAccounts;
  const agentOf = (key: string) => agentOfKey(accounts, key);
  const labelOf = (key: string) => keyLabel(accounts, key);
  const picker = agents.flatMap((agent) => [
    agent,
    ...Object.keys(accounts)
      .filter((key) => accounts[key] === agent)
      .sort(),
  ]);
  const editing = Boolean(initial);
  const { data: catalog } = useQuery<HookCatalog>(catalogQuery);
  const [name, setName] = useState(initial?.name ?? '');
  const [description, setDescription] = useState(initial?.entry.description ?? '');
  const [selected, setSelected] = useState<string[]>(() =>
    initial ? boundAgents(initial.entry, accounts) : [],
  );
  // A drafted target keeps its content when it is unticked and ticked again.
  const [drafts, setDrafts] = useState<Record<string, BindingDraft>>(() =>
    Object.fromEntries(
      (initial ? boundAgents(initial.entry, accounts) : []).map((a) => [
        a,
        bindingToDraft(agentOf(a), initial?.entry.bindings[a] ?? initial?.entry.bindings.factory),
      ]),
    ),
  );
  // Targets whose empty tab was opened with "start from scratch", so the form shows instead of the offer.
  const [started, setStarted] = useState<string[]>([]);
  // A new hook opens on its name; an existing one on its first target, where its commands are.
  const [section, setSection] = useState(() => {
    const first = picker.find((a) => selected.includes(a));
    return editing && first ? targetSection(first) : 'basics';
  });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [preview, setPreview] = useState<{ key: string; plan: HookPreview } | null>(null);
  const [showPreview, setShowPreview] = useState(false);
  const [confirmClose, setConfirmClose] = useState(false);
  // Off unless asked for: taking over a target's conflicting native hooks is never implied by an edit.
  const [takeover, setTakeover] = useState(false);

  const trimmed = name.trim();
  const nameError =
    trimmed && !HOOK_NAME.test(trimmed)
      ? t('hooks.nameHint')
      : !editing && existingNames.includes(trimmed)
        ? t('mcp.nameTaken')
        : '';
  const order = picker.filter((a) => selected.includes(a));
  const draftOf = (agent: string) => drafts[agent] ?? emptyBinding(agentOf(agent));
  const checks = Object.fromEntries(order.map((a) => [a, checkBinding(agentOf(a), draftOf(a))]));
  const unfilled = order.filter((a) => draftEmpty(agentOf(a), draftOf(a)));
  const invalid = order.filter((a) => bindingInvalid(checks[a]));
  const valid = Boolean(trimmed) && !nameError && invalid.length === 0;
  const canSave = valid && !saving;

  const entry = (): HookEntry => ({
    ...(description.trim() && { description: description.trim() }),
    ...(initial?.entry.enabled === false && { enabled: false }),
    bindings: Object.fromEntries(order.map((a) => [a, draftToBinding(agentOf(a), draftOf(a))])),
  });
  const mutation = (): HookMutation => ({
    ...(project && { project }),
    name: trimmed,
    entry: entry(),
    ...(takeover && { replace: true }),
  });
  // A preview is only good for the exact hook it was taken of; any edit makes it stale. Being busy is not an edit.
  const key = valid ? JSON.stringify(mutation()) : '';
  const fresh = preview !== null && preview.key === key;
  const shown = preview && rootPlan(preview.plan, project);

  // What the dialog holds, to tell an edit from an untouched dialog when closing.
  const snapshot = JSON.stringify([
    trimmed,
    description.trim(),
    order,
    order.map((a) => draftToBinding(agentOf(a), draftOf(a))),
  ]);
  const [initialSnapshot] = useState(snapshot);
  const dirty = snapshot !== initialSnapshot;
  const requestClose = () => {
    if (saving) return;
    if (dirty && !confirmClose) setConfirmClose(true);
    else onClose();
  };

  // Ticking stays in Targets, so several can be ticked in a row; each gets its own section.
  const toggle = (agent: string) =>
    setSelected(
      selected.includes(agent) ? selected.filter((x) => x !== agent) : [...selected, agent],
    );
  const setDraft = (agent: string, d: BindingDraft) =>
    setDrafts((prev) => ({ ...prev, [agent]: d }));
  const startFresh = (agent: string) => {
    if (isCodeAgent(agentOf(agent)))
      setDraft(agent, { ...draftOf(agent), code: codeTemplate(agentOf(agent)) });
    setStarted((prev) => [...prev, agent]);
  };

  // The dialog's height on the form, for the preview to keep; only the md-up layout has a set height.
  const formHeight = useRef<number | undefined>(undefined);
  const openPreview = async () => {
    if (!canSave) return;
    formHeight.current = window.matchMedia?.('(min-width: 768px)').matches
      ? scope.current?.closest('.ss-dlg')?.getBoundingClientRect().height
      : undefined;
    setSaving(true);
    setError('');
    const at = key;
    try {
      setPreview({ key: at, plan: await hooksApi.preview(mutation()) });
      setShowPreview(true);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const save = async (sync: boolean) => {
    if (!canSave) return;
    setSaving(true);
    setError('');
    try {
      // Sync only applies the plan the user has just seen; without a fresh one, save the source alone.
      // A project mutation syncs only its own root on the server, so this is one call for both scopes.
      const synced = sync && fresh && preview !== null;
      if (synced) await hooksApi.configure(mutation(), preview.plan.revision, true);
      else await hooksApi.save(mutation());
      onSaved(synced);
    } catch (e) {
      setError((e as Error).message);
      setSaving(false);
    }
  };

  // Cmd/Ctrl+S saves the source only, from any field or editor in the dialog.
  const scope = useRef<HTMLDivElement>(null);
  useSaveShortcut(() => void save(false), true, scope);

  const groups = hookSections({
    t,
    name: trimmed,
    nameError,
    order,
    agentOf,
    labelOf,
    draftOf,
    checks,
  });
  const ids = groups.flatMap((g) => g.items.map((item) => item.id));
  // A target unticked while its section was open leaves for the name.
  const openId = ids.includes(section) ? section : 'basics';
  const current = order.find((a) => targetSection(a) === openId);
  const pane = useRef<HTMLDivElement>(null);
  const pick = (id: string) => {
    // The sections share one scrolling pane, so each opens at its top.
    if (pane.current) pane.current.scrollTop = 0;
    setSection(id);
  };

  // The preview keeps the dialog's height on the form; its list scrolls inside.
  const previewBody = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const body = previewBody.current;
    const dialog = body?.closest('.ss-dlg');
    if (!body || !dialog || !formHeight.current) return;
    const height = (el: Element) => el.getBoundingClientRect().height;
    body.style.height = `${height(body) + formHeight.current - height(dialog)}px`;
  }, [showPreview]);
  const title = t(editing ? 'hooks.editTitle' : 'hooks.addTitle');
  const writing = shown ? new Set(shown.changes.filter(writes).map((c) => c.path)).size : 0;

  const copyFrom =
    current && unfilled.includes(current) && !started.includes(current)
      ? copySource(order, current, draftOf, agentOf)
      : undefined;
  // Keep the empty-target panel stable while the catalog loads; only offer copy once it can be checked.
  const copy =
    current && copyFrom && catalog?.[agentOf(current)]
      ? copyDraft(catalog, agentOf(copyFrom), agentOf(current), draftOf(copyFrom))
      : undefined;
  const copyWarningId = useId();

  const emptyTab = (agent: string) => {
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
    return (
      <div className="flex flex-col items-center gap-3 rounded-lg border border-dashed border-line-2 px-6 py-8 text-center">
        <h3 className="text-[15px] font-semibold">
          {t('hooks.emptyTarget.title', { agent: labelOf(agent) })}
        </h3>
        {copyFrom && dropsFilters ? (
          <p id={copyWarningId} className="ss-note warn">
            {t('hooks.emptyTarget.dropsFilters', {
              agent: labelOf(agent),
              events: droppedMatchers.join(', '),
              from: labelOf(copyFrom),
            })}
          </p>
        ) : (
          <p className="text-[13px] text-ink-2">
            {copyFrom && copy
              ? t(copyNote, {
                  from: labelOf(copyFrom),
                  agent: labelOf(agent),
                  events: sourceEvents.join(', '),
                })
              : t(
                  isCodeAgent(agentOf(agent))
                    ? 'hooks.emptyTarget.code'
                    : 'hooks.emptyTarget.scratch',
                  { agent: labelOf(agent) },
                )}
          </p>
        )}
        <div className="flex flex-wrap justify-center gap-2">
          {copyFrom && copy && (
            <Button
              variant="secondary"
              size="sm"
              onClick={() => {
                setDraft(agent, copy.draft);
                setStarted((prev) => [...prev, agent]);
              }}
              aria-describedby={dropsFilters ? copyWarningId : undefined}
              disabled={saving}
            >
              <Copy size={14} />
              {dropsFilters
                ? t('hooks.copyWithoutFilters')
                : t('hooks.copyFrom', { agent: labelOf(copyFrom) })}
            </Button>
          )}
          <Button variant="ghost" size="sm" onClick={() => startFresh(agent)} disabled={saving}>
            <Plus size={14} />
            {t('hooks.startFresh')}
          </Button>
        </div>
      </div>
    );
  };

  return (
    <DialogShell
      open
      onClose={requestClose}
      padding="none"
      preventClose={saving}
      ariaLabel={title}
      maxWidth="6xl"
      className="min-w-0"
    >
      <DialogHeader
        ref={scope}
        title={showPreview ? t('hooks.previewTitle') : title}
        subtitle={
          showPreview && shown
            ? t('hooks.previewSummary', { name: trimmed, count: String(writing) })
            : null
        }
        onClose={requestClose}
        closeDisabled={saving}
      />
      {showPreview && preview ? (
        <div ref={previewBody} className="db">
          {!fresh && (
            <div className="ss-note warn" role="alert">
              <span className="flex-1">{t('hooks.previewStale')}</span>
            </div>
          )}
          <HooksPreview plan={shown ?? preview.plan} unmanaged={unmanaged} />
          {shown?.changes.some((c) => c.action === 'conflict') && (
            <Checkbox
              label={t('hooks.takeover')}
              checked={takeover}
              disabled={saving}
              onChange={() => {
                setTakeover(!takeover);
                setPreview(null);
                setShowPreview(false);
              }}
            />
          )}
          {error && (
            <div className="ss-note bad" role="alert">
              <span className="flex-1 whitespace-pre-wrap">{error}</span>
            </div>
          )}
        </div>
      ) : (
        <form
          id="hook-form"
          className="flex min-h-0 flex-1 flex-col"
          onSubmit={(e) => {
            e.preventDefault();
            void save(false);
          }}
        >
          <div className="ruled flex min-h-0 flex-col md:h-[600px] md:flex-row">
            <SectionNav
              label={t('hooks.nav.label')}
              groups={groups}
              active={openId}
              onPick={pick}
            />
            <div ref={pane} className="db min-w-0 flex-1">
              {/* Saving can fail on any section, so the reason shows whichever one is open. */}
              {error && (
                <div className="ss-note bad" role="alert">
                  <span className="flex-1 whitespace-pre-wrap">{error}</span>
                </div>
              )}
              {openId === 'basics' && (
                <div className="flex flex-col gap-4">
                  <div className="ss-fld">
                    <label htmlFor="hook-name">{t('hooks.name')}</label>
                    <span className={`ss-inp font-mono ${nameError ? 'err' : ''}`}>
                      <input
                        id="hook-name"
                        autoFocus={!editing}
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        placeholder="block-force-push"
                        disabled={editing || saving}
                      />
                    </span>
                    {nameError && <span className="hp !text-bad">{nameError}</span>}
                  </div>
                  <div className="ss-fld">
                    <label htmlFor="hook-description">{t('hooks.description')}</label>
                    <span className="ss-inp">
                      <input
                        id="hook-description"
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                        disabled={saving}
                      />
                    </span>
                  </div>
                </div>
              )}
              {openId === 'targets' && (
                <div className="ss-fld">
                  <span className="text-[13px] font-semibold">{t('hooks.agents')}</span>
                  <div className="grid grid-cols-2 gap-x-5 gap-y-3 sm:grid-cols-3">
                    {picker.map((agent) => {
                      const on = selected.includes(agent);
                      return (
                        <button
                          key={agent}
                          type="button"
                          role="checkbox"
                          aria-checked={on}
                          className={`ss-tgl ${on ? 'on' : ''}`}
                          onClick={() => toggle(agent)}
                          disabled={saving}
                        >
                          <span className="ic">
                            <AgentIcon target={agentOf(agent)} size={20} />
                            <i>
                              <Check size={9} strokeWidth={3.5} />
                            </i>
                          </span>
                          {labelOf(agent)}
                        </button>
                      );
                    })}
                  </div>
                  {order.length === 0 && <span className="hp">{t('hooks.noAgentsNote')}</span>}
                </div>
              )}
              {current && (
                <div className="flex flex-col gap-3.5">
                  {unfilled.includes(current) &&
                  !started.includes(current) &&
                  (isCodeAgent(agentOf(current)) || copyFrom) ? (
                    emptyTab(current)
                  ) : (
                    <HookBindingEditor
                      key={current}
                      agent={agentOf(current)}
                      name={trimmed}
                      draft={draftOf(current)}
                      check={checks[current]}
                      catalog={catalog}
                      onChange={(d) => setDraft(current, d)}
                      disabled={saving}
                    />
                  )}
                  {copyFrom &&
                    copy?.notes.map((n) => (
                      <div
                        key={n.from}
                        className="flex items-center gap-2.5 rounded-[var(--r-inner)] bg-sunken px-3.5 py-3 text-[13px] text-ink-2"
                      >
                        <AgentIcon target={agentOf(current)} size={16} />
                        <span className="flex-1">
                          {n.kind === 'closest'
                            ? t('hooks.copyNote.closest', {
                                agent: labelOf(current),
                                event: n.from,
                                closest: n.to,
                                description: eventDescription(
                                  t,
                                  agentOf(current),
                                  n.to,
                                  catalogEvent(catalog, agentOf(current), n.to)?.description ?? '',
                                ),
                                from: labelOf(copyFrom),
                              })
                            : t('hooks.copyNote.none', {
                                agent: labelOf(current),
                                event: n.from,
                                from: labelOf(copyFrom),
                              })}
                        </span>
                      </div>
                    ))}
                </div>
              )}
            </div>
          </div>
        </form>
      )}
      <div className="df flex-wrap [&>span]:basis-full sm:[&>span]:basis-auto">
        {confirmClose ? (
          <>
            <span className="flex-1 text-[13px] font-semibold" role="alert">
              {t('hooks.unsaved')}
            </span>
            <Button variant="ghost" onClick={() => setConfirmClose(false)}>
              {t('hooks.keepEditing')}
            </Button>
            <Button variant="danger" onClick={onClose}>
              {t('hooks.discard')}
            </Button>
          </>
        ) : showPreview ? (
          <>
            <span className="flex-1 text-[13px] text-ink-2">{t('hooks.previewNote')}</span>
            <Button variant="ghost" onClick={() => setShowPreview(false)} disabled={saving}>
              {t('common.back')}
            </Button>
            <Button
              variant="secondary"
              loading={saving}
              disabled={!canSave}
              onClick={() => void save(false)}
            >
              {t('hooks.saveOnly')}
            </Button>
            <Button
              variant="primary"
              loading={saving}
              disabled={!fresh || !shown || shown.blocked}
              onClick={() => void save(true)}
            >
              <RefreshCw size={15} />
              {t('mcp.saveSync')}
            </Button>
          </>
        ) : (
          <>
            <span className="flex-1 text-[13px] text-ink-2">
              {unfilled.length > 0
                ? t('hooks.unfilled', {
                    count: String(unfilled.length),
                    agents: unfilled.map(labelOf).join('、'),
                  })
                : invalid.length > 0
                  ? t('hooks.incomplete', { agents: invalid.map(labelOf).join('、') })
                  : t('hooks.saveNote')}
            </span>
            <Button variant="ghost" onClick={requestClose} disabled={saving}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="secondary"
              disabled={!canSave || order.length === 0}
              onClick={() => void openPreview()}
            >
              {t('hooks.preview')}
            </Button>
            <Button
              type="submit"
              form="hook-form"
              variant="primary"
              loading={saving}
              disabled={!canSave}
            >
              {t('common.save')}
            </Button>
          </>
        )}
      </div>
    </DialogShell>
  );
}
