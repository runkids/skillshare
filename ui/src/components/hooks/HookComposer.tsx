/**
 * The form that makes or edits one hook. It only ever writes what was changed (see `hookDraft`);
 * a hook it cannot show in full opens in the full editor, `HookEditor`, instead.
 */
import { useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Bell,
  BotMessageSquare,
  ChevronDown,
  ChevronRight,
  ClipboardPaste,
  FileCode2,
  FolderGit2,
  GitBranch,
  NotebookPen,
  Plus,
  ShieldBan,
  SlidersHorizontal,
  SpellCheck,
  SquareTerminal,
  Trash2,
  WandSparkles,
  type LucideIcon,
} from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import type { HookCandidate, HookMutation } from '../../api/hooks';
import { isolatedPath, plural, useI18n, useT } from '../../i18n';
import { joinNames } from '../../lib/cliCommand';
import { useStepMove } from '../../hooks/useStepMove';
import { queryKeys } from '../../lib/queryKeys';
import { invalidate } from '../../lib/queryEvents';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';
import Button from '../Button';
import CodeEditor from '../CodeEditor';
import IconButton from '../IconButton';
import { Select } from '../Select';
import { useSaveShortcut } from '../instructions/useSaveShortcut';
import FormatCodeButton from './FormatCodeButton';
import HookAsk, { type Ask } from './HookAsk';
import { AgentToggle, Block, Naming, When } from './HookComposerParts';
import HookComposerPaste from './HookComposerPaste';
import { usePasted, type Paste } from './hookPaste';
import HookComposerPreview from './HookComposerPreview';
import HookEditor from './HookEditor';
import { HookSyncDialog, LeaveDialog, SaveButtons, SyncFiles, useHookSave } from './HookSave';
import type { Leaving } from './HookSave';
import { HookPage, HookWindow } from './HookWindow';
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
import { phrase, rich, momentName } from './hookText';
import { agentOfKey, keyLabel, rootName, scopeAgents, scopeEntries } from './hooksView';
import { useScopeAgents } from './useScopeAgents';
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
  /** Agents Skillshare can manage hooks for; defaults to all of them. */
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
  // Without the Agents' events the form cannot tell what a hook says, so the full editor takes over,
  // and stays: it asks for them again, which clears the error and may bring them after all.
  const [blind, setBlind] = useState(false);
  if (catalog.error && !catalog.data && !blind) setBlind(true);
  if (!catalog.data && !blind) return null;
  return (
    <HookWindow>
      {catalog.data && !blind ? (
        <Composer {...props} catalog={catalog.data} />
      ) : (
        <HookEditor {...props} depth={FULL} move="" />
      )}
    </HookWindow>
  );
}

/** How deep the full editor is: past the form, which can lead to it. */
const FULL = 4;

function Composer(props: Props & { catalog: HookCatalog }) {
  const {
    initial,
    existingNames,
    project,
    projects,
    accounts: configured = {},
    catalog,
    onClose,
    onSaved,
  } = props;
  const t = useT();
  const { locale } = useI18n();
  const offered = useScopeAgents(project);
  const allowed = props.agents ?? offered;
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
  const [quit, setQuit] = useState<Leaving | null>(null);
  const [paste, setPaste] = useState<Paste | null>(null);
  const [ask, setAsk] = useState<Ask | null>(null);
  const [hint, setHint] = useState<string | null>(null);
  const [renaming, setRenaming] = useState(false);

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
  const [added, setAdded] = useState<Record<string, string>>({});

  const page = full ? FULL : ask?.from ? 3 : ask ? 1 : d ? 2 : paste ? 1 : 0;
  const move = useStepMove(page);
  const root = useRef<HTMLDivElement>(null);

  const mutation = (x: Draft, replace: boolean): HookMutation => ({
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

  const it = useHookSave({
    mutation: (replace) => mutation(d!, replace),
    ready,
    onSaved: (synced, name) => onSaved(synced, name, d ? d.project : project),
  });
  const set = (p: Partial<Draft>) => {
    setMiss(null);
    it.setError('');
    setD((x) => (x ? { ...x, ...p } : x));
  };
  const open = (x: Draft, from: Origin | null = null) => {
    setOrigin(from);
    setHeld([]);
    setRenaming(false);
    setBase(snap(x));
    setSplit(Boolean(from && uniq(Object.values(x.at).map(String)).length > 1));
    setMiss(null);
    it.setError('');
    setD(x);
  };

  // The full editor saves itself; the form behind it holds the hook as it was.
  useSaveShortcut(() => d && !it.plan && !ask && it.save(), !full, root);

  if (full)
    return (
      <HookEditor
        {...props}
        depth={page}
        move={move}
        onBack={editing && !first ? undefined : () => setFull(false)}
      />
    );

  /** What every step gives its page. */
  const frame = {
    ref: root,
    tag: target && rootName(target),
    depth: page,
    move,
    busy: it.saving,
  };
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
    return (
      <HookPage
        {...frame}
        title={t(changing ? 'hooks.compose.ask.change' : 'hooks.compose.ask.write')}
        onClose={() => go('out')}
        onBack={() => go('back')}
        footer={
          <>
            <span className="hc-files">{t('hooks.compose.readOnly')}</span>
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
          </>
        }
        over={
          <LeaveDialog
            to={quit}
            title={t('hooks.compose.quit.text')}
            message={t(
              quit === 'out' && filled
                ? typed
                  ? 'hooks.compose.quit.both'
                  : 'hooks.compose.quit.form'
                : 'hooks.compose.quit.typed',
            )}
            onStay={() => setQuit(null)}
            onLeave={(to) => (to === 'back' ? setAsk(null) : onClose())}
          />
        }
      >
        <HookAsk
          ask={ask}
          setAsk={setAsk}
          keys={[...talkKeys, ...codeKeys, ...(allowed.includes('git') ? ['git'] : [])]}
          accounts={accounts}
          prompt={askPrompt(ctx, ask.want, agents, system(), now)}
          got={got}
          when={when}
        />
      </HookPage>
    );
  }

  if (!d && paste) {
    const got = paste.text.trim() ? (found.data ?? []) : [];
    const usable = got.filter((c) => !c.problems?.length);
    const idOf = (c: HookCandidate) => JSON.stringify([c.name, c.entry]);
    // Everything already saved keeps its name, also what has since been edited out of the text.
    const names = [...existingNames, ...Object.values(added)];
    /** The name each one is saved under: its own, or the next free one. */
    const saved = usable.map((c) => {
      const name = added[idOf(c)] ?? freeName(c.name, names);
      names.push(name);
      return name;
    });
    const nameOf = (c: HookCandidate) => saved[usable.indexOf(c)] ?? c.name;
    /** A hook the form can show opens in it, keeping everything else it says; others are added as they are. */
    const add = (list: HookCandidate[]) =>
      it.run(async () => {
        let last = '';
        try {
          for (const c of list) {
            last = nameOf(c);
            // A retry after a failure must not add the ones already saved a second time.
            if (added[idOf(c)]) continue;
            await hooksApi.save({ ...(project && { project }), name: last, entry: c.entry });
            const id = idOf(c);
            const name = last;
            setAdded((prev) => ({ ...prev, [id]: name }));
          }
        } catch (e) {
          await invalidate(cache, 'hooksChanged');
          throw e;
        }
        await it.done(false, last);
      });
    const use = (c: HookCandidate) => {
      const read = toDraft(ctxOf(project), nameOf(c), c.entry);
      if (!read || added[idOf(c)]) return void add([c]);
      const x = { ...read, project };
      open(x, { entry: c.entry, draft: x });
      setBase('');
    };
    const leave = (to: 'out' | 'back') =>
      paste.text.trim() ? setQuit(to) : to === 'back' ? setPaste(null) : onClose();
    return (
      <HookPage
        {...frame}
        title={t('hooks.compose.paste.title')}
        onClose={() => leave('out')}
        onBack={() => leave('back')}
        footer={
          <>
            <span className="hc-files">{it.error || t('hooks.compose.readOnly')}</span>
            <Button
              variant="primary"
              loading={it.saving}
              disabled={!usable.length}
              onClick={() => (usable.length > 1 ? void add(usable) : use(usable[0]))}
            >
              {usable.length > 1
                ? t(plural('hooks.compose.paste.addAll', usable.length), { count: usable.length })
                : t('hooks.compose.next')}
            </Button>
          </>
        }
        over={
          <LeaveDialog
            to={quit}
            title={t('hooks.compose.quit.text')}
            message={t('hooks.compose.quit.typed')}
            onStay={() => setQuit(null)}
            onLeave={(to) => (to === 'back' ? setPaste(null) : onClose())}
          />
        }
      >
        <HookComposerPaste
          paste={paste}
          setPaste={setPaste}
          keys={[...talkKeys, ...codeKeys]}
          accounts={accounts}
          found={found}
          nameOf={nameOf}
          onUse={use}
          busy={it.saving}
        />
      </HookPage>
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
        t(`hooks.compose.way.${way}.what`, {
          agents: joinNames(
            CODE_AGENTS.filter((a) => codeKeys.includes(a)).map((a) => keyLabel(configured, a)),
            locale,
          ),
        }),
        go,
      );
    return (
      <HookPage {...frame} title={t('hooks.addTitle')} onClose={onClose}>
        <div className="db">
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
            {own('full', SlidersHorizontal, () => setFull(true), true)}
          </div>
        </div>
      </HookPage>
    );
  }

  const agents = Object.keys(d.at);
  const groups = agents.length ? sortSlots(d.kind, momentsOf(d)) : held;
  const list =
    d.kind === 'talk'
      ? uniq([...keysFor(accounts, TALK_AGENTS), ...agents])
      : d.kind === 'code'
        ? uniq([
            ...keysFor(
              accounts,
              CODE_AGENTS.filter((a) => scopeAgents(Boolean(d.project)).includes(a)),
            ),
            ...agents,
          ])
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
  const notePlaceholder = t(`hooks.compose.noteHint.${d.kind}`);
  const template = d.kind === 'code' ? codeTemplate(agentOf(agents[0] ?? '')) : '';
  const missingFiles = filesMissing(d);
  const roots = !editing && !project ? (projects ?? []) : [];
  const machineOnly = 'pi-roam' in d.at;
  const problem = editing || !taken ? undefined : nameProblem(d, taken);

  return (
    <HookPage
      {...frame}
      title={d.note || (editing ? d.name : t(`hooks.compose.title.${d.kind}`))}
      onClose={() => leave('out')}
      onBack={() => leave(editing ? 'out' : 'back')}
      footer={
        <>
          <span className="hc-files">
            {changed.length > 0 ? (
              t('hooks.compose.changedList', { list: listed })
            ) : editing && !dirty ? (
              <button
                type="button"
                className="hc-other"
                disabled={it.saving}
                onClick={() => setFull(true)}
              >
                {t('hooks.compose.way.full.title')}
              </button>
            ) : (
              d.kind !== 'code' && <SyncFiles agents={agents} paths={paths} agentOf={agentOf} />
            )}
          </span>
          <SaveButtons it={it} blocked={!taken} unchanged={editing && !dirty} />
        </>
      }
      over={
        <>
          <LeaveDialog
            to={quit}
            title={t(editing ? 'hooks.compose.quit.edit' : 'hooks.compose.quit.new')}
            message={
              editing
                ? t('hooks.compose.quit.changes', { list: listed })
                : t('hooks.compose.quit.filled')
            }
            onStay={() => setQuit(null)}
            onLeave={(to) => (to === 'back' ? setD(null) : onClose())}
          />
          <HookSyncDialog
            it={it}
            name={initial?.name ?? d.name}
            project={d.project}
            unmanaged={props.unmanaged}
          />
        </>
      }
    >
      <div className="ss-pair hc-body">
        {d.kind === 'code' && (
          <section className="l hc-paste" aria-label={t('hooks.compose.code')} data-f="command">
            <div className="flex items-center gap-2">
              <h2 className="flex-1 text-[15px] font-semibold">{t('hooks.compose.code')}</h2>
              {askAI}
              <FormatCodeButton value={d.command} onChange={(command) => set({ command })} />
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
                  return (
                    <AgentToggle
                      key={a}
                      agent={agentOf(a)}
                      label={label(a)}
                      on={a in d.at}
                      one={d.kind === 'code'}
                      why={lacks(a) ? t('hooks.compose.noMoment') : undefined}
                      onToggle={() => toggle(a)}
                    />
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
          <Naming
            n={d.kind === 'code' ? undefined : d.kind === 'git' ? 3 : 4}
            note={d.note}
            onNote={(note) => set({ note })}
            placeholder={notePlaceholder}
            name={d.name}
            problem={problem}
            typing={!editing && (renaming || miss === 'name')}
            autoFocus
            onName={(name) => set({ name, named: true })}
            onRename={editing ? undefined : () => setRenaming(true)}
          >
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
                  ...(machineOnly ? [] : roots).map((r) => ({
                    value: r,
                    label: rootName(r),
                    description: isolatedPath(shortenHome(r)),
                  })),
                ]}
              />
            )}
            {roots.length > 0 && machineOnly && (
              <p className="text-[13px] text-ink-2">{t('hooks.compose.machineOnly')}</p>
            )}
          </Naming>
          {it.error && !it.plan && (
            <p role="alert" className="text-[13px] text-bad [overflow-wrap:anywhere]">
              {it.error}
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
      </div>
    </HookPage>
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
