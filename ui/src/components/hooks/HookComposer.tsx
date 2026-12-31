/**
 * The form that makes or edits one hook. It only ever writes what was changed (see `hookDraft`);
 * a hook it cannot show in full opens in the full editor, `HookDialog`, instead.
 */
import { Fragment, useEffect, useRef, useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  Bell,
  BotMessageSquare,
  Check,
  ChevronDown,
  ChevronRight,
  ClipboardPaste,
  FileCode2,
  FolderGit2,
  GitBranch,
  NotebookPen,
  Plus,
  RefreshCw,
  ShieldBan,
  SpellCheck,
  SquareTerminal,
  Trash2,
  WandSparkles,
  X,
  type LucideIcon,
} from 'lucide-react';
import { ApiError } from '../../api/http';
import { hookAgents, hooksApi } from '../../api/hooks';
import type { HookCandidate, HookMutation, HookPreview } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { useStepMove } from '../../hooks/useStepMove';
import { queryKeys } from '../../lib/queryKeys';
import { invalidate } from '../../lib/queryEvents';
import { shortenHome } from '../../lib/paths';
import AgentIcon from '../AgentIcon';
import AgentTile from '../AgentTile';
import Button from '../Button';
import CodeEditor from '../CodeEditor';
import ConfirmDialog from '../ConfirmDialog';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import IconButton from '../IconButton';
import { Checkbox } from '../Input';
import { Select } from '../Select';
import Tooltip from '../Tooltip';
import { useSaveShortcut } from '../instructions/useSaveShortcut';
import HookAsk, { type Ask } from './HookAsk';
import { Block, When } from './HookComposerParts';
import HookComposerPaste from './HookComposerPaste';
import { usePasted, type Paste } from './hookPaste';
import HookComposerPreview from './HookComposerPreview';
import HookDialog from './HookDialog';
import HooksPreview from './HooksPreview';
import { catalogQuery, codeTemplate, type HookCatalog } from './hookCatalog';
import {
  CODE_AGENTS,
  TALK_AGENTS,
  askPrompt,
  attachScript,
  autoCommand,
  badFile,
  blankDraft,
  codeDraft,
  filesMissing,
  firstMissing,
  freeName,
  gitDraft,
  hasMoment,
  kindOf,
  lostTools,
  momentsOf,
  nameProblem,
  readAnswer,
  removeScript,
  renameScript,
  slug,
  sortSlots,
  stuckTools,
  toDraft,
  toEntry,
  draftFile,
  type Draft,
  type DraftContext,
  type Missing,
  type Origin,
} from './hookDraft';
import { RECIPES, type Recipe } from './hookRecipes';
import { brief, phrase, rich, momentName } from './hookText';
import { agentOfKey, keyLabel, rootName, rootPlan, scopeEntries, writes } from './hooksView';
import { COLS } from './hookMoments';
import type { HookEntry, HookUnmanaged } from '../../api/hooks';
import { uniq } from '../../lib/uniq';

interface Props {
  /** Edit; absent means create. */
  initial?: { name: string; entry: HookEntry };
  existingNames: string[];
  /** The project root, under the hooks config, to save into. */
  project?: string;
  /** Roots a new hook may be put into, on the global page. */
  projects?: string[];
  /** Same meaning as `HookDialog`'s. */
  agents?: readonly string[];
  accounts?: Record<string, string>;
  unmanaged?: HookUnmanaged[];
  /** Picked at the start of a new hook: an Agent, a moment (`git` for Git), or a ready-made one. */
  agent?: string;
  when?: string;
  recipe?: Recipe['id'];
  onClose: () => void;
  /** `project` is the root it was saved into, which a new hook may choose. */
  onSaved: (synced: boolean, name: string, project?: string) => void;
}

const RECIPE_ICON: Record<Recipe['id'], LucideIcon> = {
  status: GitBranch,
  log: NotebookPen,
  guard: ShieldBan,
  format: WandSparkles,
  types: SpellCheck,
  notify: Bell,
};

const system = () => {
  const ua = navigator.userAgent;
  return /Mac/.test(ua) ? 'macOS' : /Win/.test(ua) ? 'Windows' : 'Linux';
};

export default function HookComposer(props: Props) {
  const catalog = useQuery<HookCatalog>(catalogQuery);
  if (catalog.data) return <Composer {...props} catalog={catalog.data} />;
  // Without the Agents' events the form cannot tell what a hook says, so the full editor takes over.
  return catalog.error ? <FullEditor {...props} /> : null;
}

function FullEditor(props: Props) {
  const name = useRef(props.initial?.name ?? '');
  return (
    <HookDialog
      initial={props.initial}
      existingNames={props.existingNames}
      project={props.project}
      agents={props.agents}
      accounts={props.accounts}
      unmanaged={props.unmanaged}
      onClose={props.onClose}
      onNamed={(saved) => (name.current = saved)}
      onSaved={(synced) => props.onSaved(synced, name.current, props.project)}
    />
  );
}

function Composer(props: Props & { catalog: HookCatalog }) {
  const {
    initial,
    existingNames,
    project,
    projects,
    agents: allowed = hookAgents,
    accounts: configured = {},
    catalog,
    onClose,
    onSaved,
  } = props;
  const t = useT();
  const cache = useQueryClient();
  const editing = Boolean(initial);

  const [first] = useState(() => {
    const ctx = { catalog, accounts: project ? {} : configured };
    const read = initial ? toDraft(ctx, initial.name, initial.entry) : null;
    return read && { ...read, project };
  });
  const [full, setFull] = useState(editing && !first);
  const [origin, setOrigin] = useState<Origin | null>(() =>
    initial && first ? { entry: initial.entry, draft: first } : null,
  );

  const ctxOf = (at?: string): DraftContext => ({ catalog, accounts: at ? {} : configured });
  const keysFor = (accounts: Record<string, string>, list: readonly string[]) =>
    list
      .filter((a) => allowed.includes(a))
      .flatMap((a) => [
        a,
        ...Object.keys(accounts)
          .filter((k) => accounts[k] === a)
          .sort(),
      ]);
  const talkKeys = keysFor(ctxOf(project).accounts, TALK_AGENTS);
  const codeKeys = keysFor(ctxOf(project).accounts, CODE_AGENTS);

  /** The Agent a new hook starts on: the page's own, then Claude Code, then any with the moment. */
  const start = (slot?: string) =>
    [props.agent, 'claude', ...talkKeys].find(
      (k) => k && talkKeys.includes(k) && (!slot || hasMoment(ctxOf(project), k, slot)),
    );
  const recipeCommand = (r: Recipe) =>
    r.command.replace('{message}', () => t(`hooks.compose.recipe.${r.id}.message`));
  const fromRecipe = (r: Recipe): Draft => {
    const agent = start(r.col);
    return {
      ...blankDraft(project),
      name: freeName(r.name, existingNames),
      named: true,
      note: t(`hooks.compose.recipe.${r.id}.title`),
      command: recipeCommand(r),
      at: agent ? { [agent]: [r.col] } : {},
      tools: r.tools ?? blankDraft().tools,
      recipe: r.id,
    };
  };

  const [d, setD] = useState<Draft | null>(() => {
    if (first) return first;
    if (editing) return null;
    const picked = RECIPES.find((r) => r.id === props.recipe);
    if (picked) return fromRecipe(picked);
    const { agent, when } = props;
    if (when === 'git' || agent === 'git') return gitDraft(project);
    if (when) {
      const key = start(when);
      return { ...blankDraft(project), at: key ? { [key]: [when] } : {} };
    }
    if (agent && codeKeys.includes(agent)) return codeDraft(agent, project);
    return null;
  });
  const snap = (x: Draft | null) =>
    JSON.stringify(x && { ...x, files: x.files.map((f) => [f.name, f.content]), named: undefined });
  const [base, setBase] = useState(() => snap(d));
  const [split, setSplit] = useState(() =>
    Boolean(first && uniq(Object.values(first.at).map(String)).length > 1),
  );
  /** The part just opened, which unfolds, and the script on its way out. */
  const [grew, setGrew] = useState<string | null>(null);
  const [cut, setCut] = useState<string | null>(null);
  // With every Agent unticked nobody holds the moments, so they wait here for the next one.
  const [held, setHeld] = useState<string[]>([]);
  const [miss, setMiss] = useState<Missing | null>(null);
  const [quit, setQuit] = useState<'out' | 'back' | null>(null);
  const [paste, setPaste] = useState<Paste | null>(null);
  const [ask, setAsk] = useState<Ask | null>(null);
  const [hint, setHint] = useState<string | null>(null);
  const [renaming, setRenaming] = useState(false);
  const [plan, setPlan] = useState<HookPreview | null>(null);
  const [takeover, setTakeover] = useState(false);
  const [refreshed, setRefreshed] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const target = d?.project ?? project;
  const ctx = ctxOf(target);
  const accounts = ctx.accounts;
  const label = (key: string) => keyLabel(accounts, key);
  const agentOf = (key: string) => agentOfKey(accounts, key);

  const inventory = useQuery({ queryKey: queryKeys.hooks, queryFn: () => hooksApi.list() });
  // A project picked here has its own names; saving over one of them must not be possible.
  const elsewhere = target !== project;
  const taken = !elsewhere
    ? existingNames
    : inventory.data
      ? Object.keys(scopeEntries(inventory.data, target))
      : null;
  const found = usePasted(paste, project);
  /** Pasted hooks already saved, by content, to their names. */
  const added = useRef(new Map<string, string>());

  const page = ask?.from ? 3 : ask ? 1 : d ? 2 : paste ? 1 : 0;
  const move = useStepMove(page);
  const root = useRef<HTMLDivElement>(null);
  // The pressed row or back arrow is gone with its step: carry the focus to the new one's title.
  const shown = useRef(page);
  useEffect(() => {
    if (shown.current === page) return;
    shown.current = page;
    root.current?.querySelector('h2')?.focus();
  }, [page]);

  const set = (p: Partial<Draft>) => {
    setMiss(null);
    setError('');
    setD((x) => (x ? { ...x, ...p } : x));
  };
  const open = (x: Draft, from: Origin | null = null) => {
    setOrigin(from);
    setHeld([]);
    setRenaming(false);
    setBase(snap(x));
    setSplit(Boolean(from && uniq(Object.values(x.at).map(String)).length > 1));
    setMiss(null);
    setError('');
    setD(x);
  };

  const mutation = (x: Draft, replace = takeover): HookMutation => ({
    ...(x.project && { project: x.project }),
    name: initial?.name ?? x.name,
    entry: toEntry(ctxOf(x.project), x, origin ?? undefined),
    ...(replace && { replace: true }),
  });

  /** Says what is missing and goes there, or true when the hook can be saved. */
  const ready = () => {
    if (!d || !taken) return false;
    const missing = firstMissing(ctx, d, editing ? null : taken);
    if (!missing) return true;
    setMiss(missing);
    const at: Record<Missing, string> = {
      command: '[data-f="command"] textarea, [data-f="command"] .cm-content',
      files: '[data-f="attach"]',
      agent: '.hc-ag:not([aria-disabled])',
      when: '.hc-mo:not([aria-disabled])',
      tool: '.hc-pick.tool',
      matcher: '.hc-raw input',
      file: '.hc-file input[aria-invalid="true"]',
      name: '[data-f="name"]',
    };
    // The name box only appears with the message.
    setTimeout(() => root.current?.querySelector<HTMLElement>(at[missing])?.focus());
    return false;
  };

  const done = async (synced: boolean, name: string) => {
    await invalidate(cache, 'hooksChanged');
    if (synced) await invalidate(cache, 'hooksSynced');
    onSaved(synced, name, d ? d.project : project);
  };
  const run = async (job: () => Promise<void>) => {
    setSaving(true);
    setError('');
    try {
      await job();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  };
  const save = () => {
    if (saving || !ready()) return;
    void run(async () => {
      const m = mutation(d!, false);
      await hooksApi.save(m);
      await done(false, m.name!);
    });
  };
  const preview = async (replace: boolean) => {
    setPlan(await hooksApi.preview(mutation(d!, replace)));
  };
  const openSync = () => {
    if (saving || !ready()) return;
    setTakeover(false);
    setRefreshed(false);
    void run(() => preview(false));
  };
  const sync = () =>
    run(async () => {
      const m = mutation(d!);
      try {
        await hooksApi.configure(m, plan!.revision, true);
      } catch (e) {
        if (!(e instanceof ApiError) || e.status !== 409) {
          // The hook may be saved, and some files written, before the sync failed.
          await invalidate(cache, 'hooksChanged');
          await invalidate(cache, 'hooksSynced');
          throw e;
        }
        // Show what a sync would write now; nothing is written until it is confirmed again.
        await preview(takeover);
        setRefreshed(true);
        return;
      }
      await done(true, m.name!);
    });

  const scope = useRef<HTMLDivElement>(null);
  useSaveShortcut(() => d && !plan && !ask && save(), true, scope);

  if (full) return <FullEditor {...props} />;

  const tag = target && <span className="ss-tag">{rootName(target)}</span>;
  /** One shell for every step, so choosing a way changes the content and not the window. */
  const frame = (
    title: string,
    sub: ReactNode,
    body: ReactNode,
    foot: ReactNode,
    close: () => void,
    back?: () => void,
    over?: ReactNode,
  ) => (
    <DialogShell
      open
      onClose={close}
      maxWidth="full"
      className="hc-win"
      padding="none"
      ariaLabel={title}
      preventClose={saving}
    >
      <div ref={root} className="hc hc-dlg">
        <div ref={scope} className="contents">
          <div className="dh">
            {back && (
              <IconButton
                icon={<ArrowLeft size={16} className="rtl:-scale-x-100" />}
                label={t('common.back')}
                onClick={back}
              />
            )}
            <div key={`t${page}`} className={`hc-title ${move}`}>
              <h2 tabIndex={-1} className="ss-h2 outline-none">
                {title}
              </h2>
              <p className="hc-line !text-[13px]" aria-live="polite">
                {sub}
              </p>
            </div>
            {tag}
            <IconButton icon={<X size={16} />} label={t('common.close')} onClick={close} />
          </div>
          <div key={page} className={`hc-page ${move}`}>
            {page ? body : <div className="db">{body}</div>}
          </div>
          {foot && <div className="df">{foot}</div>}
        </div>
      </div>
      {over}
    </DialogShell>
  );
  const leaving = (title: string, message: string, onConfirm: (to: 'out' | 'back') => void) => (
    <ConfirmDialog
      open={quit !== null}
      title={title}
      message={message}
      confirmText={t('hooks.compose.discard')}
      cancelText={t('hooks.keepEditing')}
      variant="danger"
      onCancel={() => setQuit(null)}
      onConfirm={() => {
        const to = quit!;
        setQuit(null);
        onConfirm(to);
      }}
    />
  );
  const dirty = d !== null && snap(d) !== base;

  // An AI writes it: the question on the left, its answer on the right, then the form filled in.
  if (ask) {
    const agents = ask.from && d && Object.keys(d.at).length ? Object.keys(d.at) : [ask.to];
    const kind = kindOf(agentOf(agents[0]));
    const moments = d ? (momentsOf(d).length ? momentsOf(d) : held) : [];
    const now =
      ask.from && d
        ? { when: moments, tools: d.tools, command: d.command, files: d.files }
        : undefined;
    const got = ask.reply.trim() ? readAnswer(ctx, ask.reply, agents) : null;
    const answer = got && typeof got !== 'string' ? got : null;
    const made = (): Draft => {
      const it = answer!;
      const files = it.files.map((f) => draftFile(f.name, f.content));
      if (ask.from && d)
        return {
          ...d,
          command: it.command,
          files: [...d.files.filter((x) => !it.files.some((y) => y.name === x.name)), ...files],
          name: d.name || freeName(it.name, taken ?? []),
          note: d.note || it.note,
          need: it.needs,
          recipe: undefined,
          ...(!moments.length &&
            kind !== 'code' && {
              at: Object.fromEntries(
                agents.map((a) => [a, it.when.filter((c) => hasMoment(ctx, a, c))]),
              ),
              tools: it.tools.length ? it.tools : d.tools,
            }),
        };
      return {
        ...blankDraft(project),
        kind,
        name: it.name && freeName(it.name, existingNames),
        named: Boolean(it.name),
        note: it.note,
        command: it.command,
        files,
        need: it.needs,
        tools: it.tools.length ? it.tools : blankDraft().tools,
        at: { [ask.to]: kind === 'code' ? [] : sortSlots(kind, it.when) },
      };
    };
    const typed = Boolean(ask.want.trim() || ask.reply.trim());
    // Closing from here closes the form behind it too, so what is in the form counts.
    const filled = Boolean(ask.from && dirty);
    const go = (to: 'out' | 'back') =>
      typed || (to === 'out' && filled) ? setQuit(to) : to === 'out' ? onClose() : setAsk(null);
    const x = answer && made();
    const when = !x
      ? ''
      : kind === 'code'
        ? t('hooks.compose.ask.atStart', { agent: label(agents[0]) })
        : momentsOf(x)
            .map((s) => phrase(t, s, x))
            .join(t('hooks.compose.sep')) || t('hooks.compose.ask.notChosen');
    const changing = ask.from && d?.command.trim() && d.command !== codeTemplate(agents[0]);
    return frame(
      t(changing ? 'hooks.compose.ask.change' : 'hooks.compose.ask.write'),
      t('hooks.compose.ask.noCode'),
      <HookAsk
        ask={ask}
        setAsk={setAsk}
        keys={[...talkKeys, ...codeKeys, ...(allowed.includes('git') ? ['git'] : [])]}
        accounts={accounts}
        prompt={askPrompt(ctx, ask.want, agents, system(), now)}
        got={got}
        when={when}
      />,
      <>
        <span className="hc-files">{t('hooks.compose.readOnly')}</span>
        <Button variant="ghost" onClick={() => go(ask.from ? 'back' : 'out')}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          disabled={!answer}
          onClick={() => {
            setMiss(null);
            if (ask.from) setD(x);
            else {
              open(x!);
              // Nothing of it is saved yet, so closing asks.
              setBase('');
            }
            setAsk(null);
          }}
        >
          {t(ask.from ? 'hooks.compose.ask.fill' : 'hooks.compose.next')}
        </Button>
      </>,
      () => go('out'),
      () => go('back'),
      leaving(
        t('hooks.compose.quit.text'),
        t(
          quit === 'out' && filled
            ? typed
              ? 'hooks.compose.quit.both'
              : 'hooks.compose.quit.form'
            : 'hooks.compose.quit.typed',
        ),
        (to) => (to === 'back' ? setAsk(null) : onClose()),
      ),
    );
  }

  if (!d && paste) {
    const got = paste.text.trim() ? (found.data ?? []) : [];
    const usable = got.filter((c) => !c.problems?.length);
    /** A hook the form can show opens in it, keeping everything else it says; others are added as they are. */
    const add = (list: HookCandidate[]) =>
      run(async () => {
        const names = [...existingNames];
        let last = '';
        try {
          for (const c of list) {
            // A retry after a failure must not add the ones already saved a second time.
            const id = JSON.stringify([c.name, c.entry]);
            last = added.current.get(id) ?? freeName(c.name, names);
            names.push(last);
            if (added.current.has(id)) continue;
            await hooksApi.save({ ...(project && { project }), name: last, entry: c.entry });
            added.current.set(id, last);
          }
        } catch (e) {
          await invalidate(cache, 'hooksChanged');
          throw e;
        }
        await done(false, last);
      });
    const use = (c: HookCandidate) => {
      const name = freeName(c.name, existingNames);
      const read = toDraft(ctxOf(project), name, c.entry);
      if (!read) return void add([c]);
      const x = { ...read, project };
      open(x, { entry: c.entry, draft: x });
      setBase('');
    };
    const leave = (to: 'out' | 'back') =>
      paste.text.trim() ? setQuit(to) : to === 'back' ? setPaste(null) : onClose();
    return frame(
      t('hooks.compose.paste.title'),
      t('hooks.compose.paste.sub'),
      <HookComposerPaste
        paste={paste}
        setPaste={setPaste}
        keys={[...TALK_AGENTS].filter((a) => allowed.includes(a))}
        found={found}
        onUse={use}
        busy={saving}
      />,
      <>
        <span className="hc-files">{error || t('hooks.compose.readOnly')}</span>
        <Button variant="ghost" onClick={() => leave('out')}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          loading={saving}
          disabled={!usable.length}
          onClick={() => (usable.length > 1 ? void add(usable) : use(usable[0]))}
        >
          {usable.length > 1
            ? t(plural('hooks.compose.paste.addAll', usable.length), { count: usable.length })
            : t('hooks.compose.next')}
        </Button>
      </>,
      () => leave('out'),
      () => leave('back'),
      leaving(t('hooks.compose.quit.text'), t('hooks.compose.quit.typed'), (to) =>
        to === 'back' ? setPaste(null) : onClose(),
      ),
    );
  }

  if (!d) {
    const code = props.agent && codeKeys.includes(props.agent) ? props.agent : codeKeys[0];
    /** The row the other add dialogs use for a choice: icon, name, one line about it, arrow. */
    const choice = (Icon: LucideIcon, key: string, title: string, what: string, go: () => void) => (
      <button key={key} type="button" className="ss-r link w-full !px-3.5 text-left" onClick={go}>
        <Icon size={18} className="shrink-0 text-ink-2" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="font-semibold">{title}</span>
          <span className="text-[12.5px] text-ink-3">{what}</span>
        </span>
        <ChevronRight size={15} className="shrink-0 text-ink-3" />
      </button>
    );
    const own = (way: string, Icon: LucideIcon, go: () => void, shown: boolean) =>
      shown &&
      choice(
        Icon,
        way,
        t(`hooks.compose.way.${way}.title`),
        t(`hooks.compose.way.${way}.what`),
        go,
      );
    return frame(
      t('hooks.addTitle'),
      t('hooks.compose.about'),
      <>
        {talkKeys.length > 0 && (
          <div className="grid gap-2.5 sm:grid-cols-2">
            {RECIPES.filter((r) => start(r.col)).map((r) => (
              <div key={r.id} className="ss-list hc-rec !shadow-none">
                {choice(
                  RECIPE_ICON[r.id],
                  r.id,
                  t(`hooks.compose.recipe.${r.id}.title`),
                  phrase(t, r.col, fromRecipe(r)),
                  () => open(fromRecipe(r)),
                )}
              </div>
            ))}
          </div>
        )}
        <div className="ss-list hc-own !shadow-none">
          <div className="ss-gh text-ink-2">{t('hooks.compose.otherWays')}</div>
          {own(
            'ai',
            BotMessageSquare,
            () => setAsk({ to: start() ?? code ?? 'git', want: '', reply: '' }),
            true,
          )}
          {own(
            'command',
            SquareTerminal,
            () => {
              const key = start();
              open({ ...blankDraft(project), at: key ? { [key]: [] } : {} });
            },
            talkKeys.length > 0,
          )}
          {own('git', FolderGit2, () => open(gitDraft(project)), allowed.includes('git'))}
          {own('code', FileCode2, () => open(codeDraft(code, project)), codeKeys.length > 0)}
          {own(
            'paste',
            ClipboardPaste,
            () => setPaste({ agent: agentOf(start() ?? 'claude'), text: '' }),
            talkKeys.length > 0,
          )}
          {own('full', Plus, () => setFull(true), true)}
        </div>
      </>,
      null,
      onClose,
    );
  }

  const agents = Object.keys(d.at);
  const groups = agents.length ? sortSlots(d.kind, momentsOf(d)) : held;
  const list =
    d.kind === 'talk'
      ? uniq([...keysFor(accounts, TALK_AGENTS), ...agents])
      : d.kind === 'code'
        ? uniq([...keysFor(accounts, CODE_AGENTS), ...agents])
        : [];
  const lacks = (a: string) =>
    d.kind === 'talk' &&
    groups.length > 0 &&
    !(a in d.at) &&
    !groups.some((c) => hasMoment(ctx, a, c));
  // Ticked together, Agents share the moments; one that does not know a moment is told apart here.
  const short =
    d.kind === 'talk' && !split
      ? agents
          .map((a) => [a, groups.filter((c) => !hasMoment(ctx, a, c))] as const)
          .filter(([, c]) => c.length)
      : [];
  const moment = (slot: string) => {
    setMiss(null);
    if (!agents.length)
      return setHeld(
        held.includes(slot) ? held.filter((x) => x !== slot) : sortSlots(d.kind, [...held, slot]),
      );
    const off = groups.includes(slot);
    const next = Object.entries(d.at).map(
      ([a, cols]) =>
        [
          a,
          off
            ? cols.filter((x) => x !== slot)
            : hasMoment(ctx, a, slot)
              ? sortSlots(d.kind, [...cols, slot])
              : cols,
        ] as const,
    );
    // An Agent left without a moment while others have one is unticked: nothing would be written for it.
    const some = next.filter(([, cols]) => cols.length);
    set({ at: Object.fromEntries(some.length ? some : next) });
  };
  const noTool = agents.filter((a) => lostTools(ctx, d, a).length);
  const recipe = RECIPES.find((r) => r.id === d.recipe);
  const odd =
    recipe && d.command === recipeCommand(recipe)
      ? agents.filter((a) => !recipe.works.includes(agentOf(a)))
      : [];
  const need = recipe ? t(`hooks.compose.recipe.${recipe.id}.need`) : d.need;
  const askAI = (
    <Button
      size="sm"
      variant="ghost"
      className="-my-1"
      onClick={() => setAsk({ to: agents[0] ?? 'claude', want: '', reply: '', from: true })}
    >
      <BotMessageSquare size={14} />
      {t(
        d.command.trim() && d.command !== codeTemplate(agentOf(agents[0] ?? ''))
          ? 'hooks.compose.ask.change'
          : 'hooks.compose.ask.write',
      )}
    </Button>
  );
  const paths =
    (d.project ? inventory.data?.projectPaths?.[d.project] : inventory.data?.paths) ?? {};
  const files = uniq(agents.map((a) => paths[a]).filter(Boolean)).map(shortenHome);
  const names = taken ?? [];
  const changed = origin && editing ? changes(d, origin.draft) : [];
  const listed = changed.map((c) => t(`hooks.compose.changed.${c}`)).join(t('hooks.compose.sep'));
  const leave = (to: 'out' | 'back') =>
    dirty ? setQuit(to) : to === 'out' ? onClose() : setD(null);
  const toggle = (a: string) => {
    const { [a]: had, ...rest } = d.at;
    if (d.kind === 'code') {
      // Each of these Agents has its own API, so the starting point follows until it is edited.
      const blank = !d.command.trim() || agents.some((x) => codeTemplate(agentOf(x)) === d.command);
      return set({ at: { [a]: [] }, ...(blank && { command: codeTemplate(agentOf(a)) }) });
    }
    if (had && !Object.keys(rest).length) setHeld(groups);
    // An Agent ticked again gets back its own moments where they are told apart.
    const own = split ? origin?.draft.at[a] : undefined;
    set({ at: had ? rest : { ...d.at, [a]: own ?? groups.filter((c) => hasMoment(ctx, a, c)) } });
  };
  const whom = (keys: string[]) => (
    <b>
      {keys.length > 3
        ? t(plural('hooks.compose.agentCount', keys.length), { count: keys.length })
        : keys.map(label).join(t('hooks.compose.sep'))}
    </b>
  );
  /** A moment some of the Agents do not run at says whose it is, by the shorter list. */
  const only = (slot: string) => {
    const yes = agents.filter((a) => d.at[a].includes(slot));
    const no = agents.filter((a) => !d.at[a].includes(slot));
    if (!no.length) return null;
    return no.length < yes.length
      ? rich(t('hooks.compose.except'), { agents: whom(no) })
      : rich(t('hooks.compose.only'), { agents: whom(yes) });
  };
  const short1 = brief(d.command);
  const action =
    d.kind === 'code'
      ? t('hooks.compose.action.file')
      : short1.length > 40 && d.note
        ? editing
          ? t('hooks.compose.action.named', { name: d.note })
          : t('hooks.compose.action.this')
        : short1
          ? rich(t('hooks.compose.action.run'), { command: <code>{short1}</code> })
          : t('hooks.compose.action.yours');
  const whenText =
    d.kind === 'code' ? (
      <>{t('hooks.compose.atStartup')}</>
    ) : (
      groups.map((g, i) => (
        <Fragment key={g}>
          {i > 0 && t('hooks.compose.sep')}
          <b>{phrase(t, g, d)}</b>
          {only(g)}
        </Fragment>
      ))
    );
  const sub = rich(
    t(
      !agents.length
        ? 'hooks.compose.summary.noAgent'
        : d.kind !== 'code' && !groups.length
          ? 'hooks.compose.summary.noWhen'
          : 'hooks.compose.summary.full',
    ),
    { when: whenText, agents: whom(agents), action },
  );
  const notePlaceholder = t(`hooks.compose.noteHint.${d.kind}`);
  const template = d.kind === 'code' ? codeTemplate(agentOf(agents[0] ?? '')) : '';
  const missingFiles = filesMissing(d);
  const roots = !editing && !project ? (projects ?? []) : [];
  const problem = editing || !taken ? undefined : nameProblem(d, taken);
  const planned = plan && rootPlan(plan, d.project);
  // Taking over only replaces this hook's own registrations; another hook's conflict stays.
  const conflicts = planned?.changes.some(
    (c) => c.action === 'conflict' && c.name === (initial?.name ?? d.name),
  );
  // One sync writes everything that waits, so the other hooks in it are named.
  const others = uniq(
    (planned?.changes ?? [])
      .filter((c) => writes(c) && c.name !== (initial?.name ?? d?.name))
      .map((c) => c.name),
  );
  const writing = planned ? new Set(planned.changes.filter(writes).map((c) => c.path)).size : 0;

  return frame(
    d.note || (editing ? d.name : t(`hooks.compose.title.${d.kind}`)),
    sub,
    <div className="ss-pair hc-body">
      {d.kind === 'code' && (
        <section className="l hc-paste" aria-label={t('hooks.compose.code')} data-f="command">
          <div className="flex items-center gap-2">
            <h2 className="flex-1 text-[15px] font-semibold">{t('hooks.compose.code')}</h2>
            {askAI}
          </div>
          <CodeEditor
            lang="javascript"
            fill
            ariaLabel={t('hooks.compose.code')}
            className={`min-h-[260px] flex-1 ${miss === 'command' ? '!border-bad' : ''}`}
            value={d.command}
            placeholder={template ? '' : t('hooks.compose.codeHint')}
            onChange={(command) => set({ command })}
          />
          {miss === 'command' && (
            <span className="text-[13px] text-bad">{t('hooks.compose.codeMissing')}</span>
          )}
        </section>
      )}
      <div className={d.kind === 'code' ? 'r' : 'l hc-form'}>
        {d.kind !== 'code' && (
          <When
            d={d}
            set={set}
            taken={groups}
            onToggle={moment}
            offered={(slot) => !agents.length || agents.some((a) => hasMoment(ctx, a, slot))}
            missing={miss === 'when'}
            bad={miss === 'tool'}
            setHint={setHint}
          />
        )}
        {d.kind !== 'code' && (
          <Block n={2} title={t('hooks.compose.what')} aside={askAI}>
            <div className="ss-fld" data-f="command">
              <textarea
                aria-label={t('hooks.compose.command')}
                aria-invalid={miss === 'command' || missingFiles}
                className={`ss-inp area font-mono !min-h-[76px] ${miss === 'command' || missingFiles ? 'err' : ''}`}
                spellCheck={false}
                value={d.command}
                placeholder={t('hooks.compose.commandHint')}
                onChange={(e) =>
                  set({
                    command: e.target.value,
                    ...(!d.named && !editing && { name: slug(e.target.value, names) }),
                  })
                }
              />
              {miss === 'command' && (
                <span className="text-[13px] text-bad">{t('hooks.compose.commandMissing')}</span>
              )}
              {missingFiles && (
                <span className="text-[13px] text-bad">{t('hooks.compose.filesMissing')}</span>
              )}
              {d.files.some((f) => autoCommand(d, f.name)) && (
                <span className="text-[12.5px] text-ink-2">{t('hooks.compose.filesStored')}</span>
              )}
            </div>
            {need && <p className="text-[13px] text-ink-2">{need}</p>}
            {d.files.map((f) => {
              const bad = miss === 'file' && badFile(d, f);
              return (
                <div
                  key={f.id}
                  className={`hc-open ${grew === f.id ? 'grow' : ''} ${cut === f.id ? 'out' : ''}`}
                  inert={cut === f.id}
                  onTransitionEnd={(e) => {
                    if (cut !== f.id || e.target !== e.currentTarget) return;
                    setCut(null);
                    set(removeScript(d, f.id));
                  }}
                >
                  <div>
                    <div className="hc-file">
                      <span className="flex items-center gap-2">
                        <input
                          aria-label={t('hooks.compose.fileName')}
                          aria-invalid={bad}
                          className={`ss-inp min-w-0 flex-1 font-mono ${bad ? 'err' : ''}`}
                          value={f.name}
                          placeholder="check.sh"
                          onChange={(e) => {
                            const next = renameScript(d, f.id, e.target.value);
                            set({
                              ...next,
                              ...(!d.named && !editing && { name: slug(next.command, names) }),
                            });
                          }}
                        />
                        <IconButton
                          icon={<Trash2 size={15} />}
                          label={t('hooks.compose.removeFile')}
                          onClick={() => setCut(f.id)}
                        />
                      </span>
                      <textarea
                        aria-label={t('hooks.compose.fileContent')}
                        className="ss-inp area !min-h-[92px] font-mono"
                        spellCheck={false}
                        value={f.content}
                        placeholder="#!/bin/sh"
                        onChange={(e) =>
                          set({
                            files: d.files.map((x) =>
                              x.id === f.id ? { ...x, content: e.target.value } : x,
                            ),
                          })
                        }
                      />
                      {bad ? (
                        <span className="text-[13px] text-bad">
                          {t('hooks.compose.fileNameBad')}
                        </span>
                      ) : (
                        !d.command.includes(`{files}/${f.name}`) && (
                          <span className="text-[12.5px] text-ink-2 [overflow-wrap:anywhere]">
                            {rich(t('hooks.compose.writeInCommand'), {
                              path: (
                                <code className="font-mono">{`{files}/${f.name || 'check.sh'}`}</code>
                              ),
                            })}
                          </span>
                        )
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
            <div className="hc-side">
              <button
                type="button"
                data-f="attach"
                className="hc-other"
                onClick={() => {
                  const next = attachScript(d);
                  setGrew(next.files[next.files.length - 1].id);
                  set({
                    ...next,
                    ...(!d.named && !editing && { name: slug(next.command, names) }),
                  });
                }}
              >
                <Plus size={14} />
                {t('hooks.compose.attach')}
              </button>
              {d.kind === 'talk' && (
                <label>
                  {rich(t('hooks.compose.timeout'), {
                    input: (
                      <input
                        aria-label={t('hooks.compose.timeoutLabel')}
                        className="ss-inp"
                        inputMode="numeric"
                        value={d.timeout}
                        placeholder={t('hooks.compose.default')}
                        onChange={(e) => set({ timeout: e.target.value.replace(/\D/g, '') })}
                      />
                    ),
                  })}
                </label>
              )}
            </div>
          </Block>
        )}
        {d.kind !== 'git' && (
          <Block
            n={d.kind === 'code' ? undefined : 3}
            title={t(d.kind === 'code' ? 'hooks.compose.whichOne' : 'hooks.compose.which')}
          >
            <div
              className="flex flex-wrap gap-x-6 gap-y-1"
              role={d.kind === 'code' ? 'radiogroup' : 'group'}
              aria-label={t(d.kind === 'code' ? 'hooks.compose.whichOne' : 'hooks.compose.which')}
            >
              {list.map((a) => {
                const on = a in d.at;
                const none = lacks(a);
                const why = none ? t('hooks.compose.noMoment') : '';
                const button = (
                  <button
                    type="button"
                    role={d.kind === 'code' ? 'radio' : 'checkbox'}
                    aria-checked={on}
                    aria-disabled={none || undefined}
                    aria-label={none ? `${label(a)}${t('hooks.compose.sep')}${why}` : label(a)}
                    className={`ss-tgl hc-ag ${on ? 'on' : ''}`}
                    onClick={() => !none && toggle(a)}
                  >
                    <span className="ic">
                      <AgentIcon target={agentOf(a)} size={20} />
                      <i>
                        <Check size={9} strokeWidth={3.5} />
                      </i>
                    </span>
                    <span className="flex min-w-0 flex-col">
                      {label(a)}
                      {none && <small>{why}</small>}
                    </span>
                  </button>
                );
                return none ? (
                  <Tooltip key={a} content={why}>
                    {button}
                  </Tooltip>
                ) : (
                  <Fragment key={a}>{button}</Fragment>
                );
              })}
            </div>
            {d.kind === 'code' && 'opencode' in d.at && (
              <p className="text-[13px] text-ink-2">{t('hooks.compose.opencode')}</p>
            )}
            {miss === 'agent' && (
              <p className="text-[13px] text-bad">{t('hooks.compose.agentMissing')}</p>
            )}
            {odd.map((a) => (
              <p key={a} className="text-[13px] text-warn">
                {t(
                  recipe!.fails.includes(agentOf(a))
                    ? 'hooks.compose.recipeFails'
                    : 'hooks.compose.recipeUnknown',
                  { agent: label(a) },
                )}
              </p>
            ))}
            {noTool.map((a) => (
              <p key={a} className={`text-[13px] ${miss === 'tool' ? 'text-bad' : 'text-warn'}`}>
                {t(stuckTools(ctx, d, a) ? 'hooks.compose.noToolAll' : 'hooks.compose.noTool', {
                  agent: label(a),
                  tools: lostTools(ctx, d, a)
                    .map((x) => t(`hooks.compose.tool.${x}`))
                    .join(t('hooks.compose.sep')),
                })}
              </p>
            ))}
            {short.map(([a, c]) => (
              <p key={a} className="text-[13px] text-warn">
                {t('hooks.compose.lacksMoments', {
                  agent: label(a),
                  moments: c.map((s) => momentName(t, s)).join(t('hooks.compose.sep')),
                })}
              </p>
            ))}
            {d.kind === 'talk' &&
              agents.length > 1 &&
              groups.length > 0 &&
              (split ? (
                <div className={`hc-open ${grew === 'split' ? 'grow' : ''}`}>
                  <div className="hc-split">
                    {agents.map((a) => (
                      <div key={a}>
                        <AgentTile target={agentOf(a)} size="md" />
                        <span className="min-w-0 flex-1 truncate">{label(a)}</span>
                        <Select
                          size="sm"
                          quiet
                          align="end"
                          ariaLabel={t('hooks.compose.momentsOf', { agent: label(a) })}
                          values={d.at[a]}
                          summary={
                            d.at[a].map((c) => momentName(t, c)).join(t('hooks.compose.sep')) ||
                            t('hooks.compose.pickMoment')
                          }
                          onChangeValues={(v: string[]) =>
                            v.length && set({ at: { ...d.at, [a]: sortSlots('talk', v) } })
                          }
                          options={COLS.filter((c) => hasMoment(ctx, a, c)).map((c) => ({
                            value: c,
                            label: momentName(t, c),
                          }))}
                        />
                      </div>
                    ))}
                  </div>
                </div>
              ) : (
                <button
                  type="button"
                  className="hc-other self-start"
                  onClick={() => {
                    setGrew('split');
                    setSplit(true);
                  }}
                >
                  {t('hooks.compose.split')}
                  <ChevronDown size={14} />
                </button>
              ))}
          </Block>
        )}
        <Block
          n={d.kind === 'code' ? undefined : d.kind === 'git' ? 3 : 4}
          title={t('hooks.compose.naming')}
        >
          <input
            aria-label={t('hooks.compose.note')}
            className="ss-inp"
            value={d.note}
            placeholder={notePlaceholder}
            onChange={(e) => set({ note: e.target.value })}
          />
          {!editing && (renaming || miss === 'name') ? (
            <div className="ss-fld">
              <span>{t('hooks.compose.nameInFile')}</span>
              <input
                autoFocus
                data-f="name"
                aria-label={t('hooks.compose.nameLabel')}
                aria-invalid={Boolean(problem)}
                className={`ss-inp font-mono ${problem ? 'err' : ''}`}
                value={d.name}
                placeholder="run-tests"
                onChange={(e) => set({ name: e.target.value, named: true })}
              />
              {problem && (
                <span className="text-[13px] text-bad">{t(`hooks.compose.name.${problem}`)}</span>
              )}
            </div>
          ) : (
            d.name && (
              <p className="-my-1 flex flex-wrap items-baseline gap-x-2 text-[13px] text-ink-2">
                <span className="min-w-0 [overflow-wrap:anywhere]">
                  {rich(t('hooks.compose.calledInFile'), {
                    name: <code className="font-mono text-[12.5px] text-ink">{d.name}</code>,
                  })}
                </span>
                {!editing && (
                  <button
                    type="button"
                    className="hc-other underline underline-offset-2"
                    onClick={() => setRenaming(true)}
                  >
                    {t('hooks.compose.rename')}
                  </button>
                )}
              </p>
            )
          )}
          {roots.length > 0 && (
            <Select
              label={t('hooks.compose.saveIn')}
              value={d.project ?? ''}
              onChange={(value: string) => {
                const inside = value || undefined;
                // A project has no accounts, so their ticks do not move with the hook.
                const at = Object.fromEntries(
                  Object.entries(d.at).filter(([a]) => !inside || !(a in configured)),
                );
                set({ project: inside, at });
              }}
              options={[
                { value: '', label: t('hooks.compose.global') },
                ...roots.map((r) => ({
                  value: r,
                  label: rootName(r),
                  description: shortenHome(r),
                })),
              ]}
            />
          )}
        </Block>
        {error && !plan && (
          <p role="alert" className="text-[13px] text-bad [overflow-wrap:anywhere]">
            {error}
          </p>
        )}
      </div>
      {d.kind !== 'code' && (
        <HookComposerPreview
          d={d}
          accounts={accounts}
          taken={groups}
          hint={hint}
          runsAt={(a, slot) => hasMoment(ctx, a, slot)}
          mutation={{
            ...mutation(d, false),
            name: initial?.name ?? (nameProblem(d, []) ? 'new-hook' : d.name),
          }}
        />
      )}
    </div>,
    <>
      <span className="hc-files">
        {changed.length > 0 ? (
          t('hooks.compose.changedList', { list: listed })
        ) : editing && !dirty ? (
          <button type="button" className="hc-other" onClick={() => setFull(true)}>
            {t('hooks.compose.way.full.title')}
          </button>
        ) : d.kind === 'code' || !files.length ? null : (
          <>
            <span className="hide-s">{t('hooks.compose.syncWrites')}</span>
            <span className="ss-stack">
              {agents.map((a) => (
                <AgentTile key={a} target={agentOf(a)} iconSize={13} title={paths[a]} />
              ))}
            </span>
            {files.length === 1 ? (
              <code>{files[0]}</code>
            ) : (
              <span>
                {t(plural('hooks.compose.fileCount', files.length), { count: files.length })}
              </span>
            )}
          </>
        )}
      </span>
      <Button variant="ghost" onClick={() => leave('out')} disabled={saving}>
        {t('common.cancel')}
      </Button>
      <Button
        variant="secondary"
        loading={saving && !plan}
        disabled={saving || !taken || (editing && !dirty)}
        onClick={save}
      >
        {t('common.save')}
      </Button>
      <Button variant="primary" disabled={saving || !taken} onClick={openSync}>
        <RefreshCw size={15} />
        {t('mcp.saveSync')}
      </Button>
    </>,
    () => leave('out'),
    editing ? undefined : () => leave('back'),
    <>
      {leaving(
        t(editing ? 'hooks.compose.quit.edit' : 'hooks.compose.quit.new'),
        editing
          ? t('hooks.compose.quit.changes', { list: listed })
          : t('hooks.compose.quit.filled'),
        (to) => (to === 'back' ? setD(null) : onClose()),
      )}
      {plan && planned && (
        <DialogShell
          open
          onClose={() => setPlan(null)}
          maxWidth="3xl"
          padding="none"
          preventClose={saving}
        >
          <DialogHeader
            title={t('hooks.previewTitle')}
            subtitle={
              t(plural('hooks.compose.sync.files', writing), { count: String(writing) }) +
              (others.length
                ? t('hooks.compose.sync.others', { names: others.join(t('hooks.compose.sep')) })
                : '')
            }
            onClose={() => setPlan(null)}
          />
          <div className="db flex flex-col gap-3">
            {refreshed && <p className="ss-note warn">{t('hooks.compose.sync.refreshed')}</p>}
            <HooksPreview plan={planned} unmanaged={props.unmanaged} />
            {(conflicts || takeover) && (
              <Checkbox
                label={t('hooks.takeover')}
                checked={takeover}
                disabled={saving}
                onChange={() => {
                  setTakeover(!takeover);
                  void run(() => preview(!takeover));
                }}
              />
            )}
            {planned.blocked && (
              <p className="text-[13px] text-ink-2">{t('hooks.compose.sync.blocked')}</p>
            )}
            {error && (
              <p role="alert" className="text-[13px] text-bad [overflow-wrap:anywhere]">
                {error}
              </p>
            )}
          </div>
          <div className="df flex-wrap">
            <span className="flex-1 text-[13px] text-ink-2">{t('hooks.previewNote')}</span>
            <Button variant="ghost" onClick={() => setPlan(null)} disabled={saving}>
              {t('common.back')}
            </Button>
            <Button variant="secondary" loading={saving} onClick={save}>
              {t('hooks.saveOnly')}
            </Button>
            <Button
              variant="primary"
              loading={saving}
              disabled={planned.blocked}
              onClick={() => void sync()}
            >
              <RefreshCw size={15} />
              {t('mcp.saveSync')}
            </Button>
          </div>
        </DialogShell>
      )}
    </>,
  );
}

/** What differs from the hook as it was opened, as the footer names it. */
function changes(d: Draft, was: Draft) {
  const agents = Object.keys(d.at);
  const both = agents.filter((a) => a in was.at);
  const moments = (x: Draft) => JSON.stringify(both.map((a) => sortSlots(x.kind, x.at[a])));
  const scripts = (x: Draft) => JSON.stringify(x.files.map((f) => [f.name, f.content]));
  return (
    [
      ['note', d.note !== was.note],
      ['command', d.command !== was.command],
      ['when', moments(d) !== moments(was)],
      ['agents', [...agents].sort().join() !== Object.keys(was.at).sort().join()],
      ['tools', d.tools.join() !== was.tools.join() || d.raw !== was.raw],
      ['timeout', d.timeout !== was.timeout],
      ['files', scripts(d) !== scripts(was)],
    ] as const
  )
    .filter(([, differs]) => differs)
    .map(([key]) => key);
}
