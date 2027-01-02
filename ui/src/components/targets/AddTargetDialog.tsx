import { targetDisplay } from '../../lib/targetDisplay';
import { useState } from 'react';
import type { ReactNode } from 'react';
import {
  ArrowLeft,
  Check,
  ChevronDown,
  ChevronRight,
  FolderPlus,
  Plus,
  Search,
  Users,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { api, type AvailableTarget, type Target } from '../../api/client';
import { staleTimes } from '../../lib/queryKeys';
import { useAppContext } from '../../context/AppContext';
import { shortenHome } from '../../lib/paths';
import { useI18n, plural } from '../../i18n';
import AgentStack from '../AgentStack';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Reveal from '../Reveal';
import { setupPathProblem } from '../instructions/instructionsView';
import { mcpClient } from '../mcp/mcpView';
import { useMcpQuery } from '../../hooks/useSharedQueries';
import AccountTargetForm from './AccountTargetForm';
import CustomTargetForm from './CustomTargetForm';
import KnownTargetPanel from './KnownTargetPanel';

const PREVIEW_COUNT = 5;
const SHARED_ICONS = 5;

// An account's executable is a name looked up on PATH or a full path; a relative path would
// depend on where skillshare runs, and nothing goes through a shell to split arguments.
const cliProblem = (cli: string) =>
  /[\\/]/.test(cli) ? !/^(\/|~[\\/]|[A-Za-z]:[\\/])/.test(cli) : /\s/.test(cli);

// Muse reads its plugins from $XDG_DATA_HOME/muse, so the folder is absolute (or under ~) and named muse.
const dataDirProblem = (dir: string) =>
  !/^(\/|~[\\/]|[A-Za-z]:[\\/])/.test(dir) ||
  dir
    .replace(/[\\/]+$/, '')
    .split(/[\\/]/)
    .pop() !== 'muse';

/** Pick a known tool (defaults filled from targets.yaml), describe a custom one, or add another account of a known one. */
export default function AddTargetDialog({
  available,
  initial,
  existing,
  targets = [],
  onClose,
  onAdded,
}: {
  available: AvailableTarget[];
  initial?: string;
  existing: string[];
  /** Configured targets, to say what a tool that reads one of their folders would see */
  targets?: Target[];
  onClose: () => void;
  onAdded: (name: string) => void;
}) {
  const { t } = useI18n();
  const { isProjectMode } = useAppContext();
  const pool = available.filter((a) => !a.installed).sort((a, b) => a.name.localeCompare(b.name));
  const [query, setQuery] = useState('');
  const [showAll, setShowAll] = useState(false);
  const [mode, setMode] = useState<'known' | 'custom' | 'account'>('known');
  const custom = mode !== 'known';
  // Another account is another config folder of an Agent; its paths follow the folder.
  const accountAgents = available
    .filter((a) => a.configDir)
    .sort((a, b) => a.name.localeCompare(b.name));
  const [account, setAccount] = useState({
    agent: accountAgents[0]?.name ?? '',
    dir: '',
    named: false,
    cli: '',
    dataDir: '',
  });
  const [draft, setDraft] = useState(() => {
    const first =
      pool.find((a) => a.name === initial) ??
      pool.find((a) => a.name === 'universal') ??
      pool.find((a) => a.detected);
    return { name: first?.name ?? '', path: first?.path ?? '', agentPath: first?.agentPath ?? '' };
  });
  // A tool that already reads another target's skills folder gets no second copy unless asked.
  const [skills, setSkills] = useState(
    () =>
      !(
        pool.find((a) => a.name === initial) ??
        pool.find((a) => a.name === 'universal') ??
        pool.find((a) => a.detected)
      )?.readsFrom?.length,
  );
  // A custom tool's instruction file, so its file tab works right after adding it.
  const [instructions, setInstructions] = useState({ path: '', import: false });
  const instructionsProblem =
    mode === 'custom' ? setupPathProblem(instructions.path, isProjectMode) : null;
  const instructionsExample = `${isProjectMode ? '' : '~/'}.${draft.name.trim() || 'my-tool'}/AGENTS.md`;
  const mcp = useMcpQuery({ staleTime: staleTimes.extras, enabled: !isProjectMode });
  const mcpPaths = mcp.data?.paths ?? {};
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const q = query.trim().toLowerCase();
  const matches = q
    ? pool.filter(
        (a) => a.name.toLowerCase().includes(q) || targetDisplay(a.name).toLowerCase().includes(q),
      )
    : pool;
  // universal is one folder many tools read; until it is a target it leads the list with who reads it.
  const shared = matches.find((a) => a.name === 'universal');
  const found = matches.filter((a) => a.detected && a !== shared);
  const others = matches.filter((a) => !a.detected && a !== shared);
  const shownOthers = q || showAll ? others : others.slice(0, PREVIEW_COUNT);
  const known = pool.find((a) => a.name === draft.name);

  const taken = custom && existing.includes(draft.name.trim());
  // The rule of validate.TargetName in the CLI, whose reserved words the server names.
  const invalid = custom && Boolean(draft.name.trim()) && !/^[a-z][\w-]*$/i.test(draft.name.trim());
  const nameProblem = taken
    ? t('targets.add.nameTaken')
    : invalid
      ? t('targets.add.nameInvalid')
      : '';
  const accountAgent = accountAgents.find((a) => a.name === account.agent);
  const dir = account.dir.trim().replace(/[\\/]+$/, '');
  const moved = (path?: string) =>
    path && accountAgent?.configDir && dir && path.startsWith(accountAgent.configDir)
      ? dir + path.slice(accountAgent.configDir.length)
      : '';
  // Codex reads the shared ~/.agents/skills, outside its config folder; an account's skills
  // are always in its own folder.
  const accountSkills = dir && accountAgent ? moved(accountAgent.path) || `${dir}/skills` : '';
  const cli = account.cli.trim();
  const cliInvalid = mode === 'account' && cliProblem(cli);
  const isMuse = mode === 'account' && account.agent === 'muse';
  const dataDir = isMuse ? account.dataDir.trim() : '';
  const dataDirInvalid = Boolean(dataDir) && dataDirProblem(dataDir);
  const canAdd =
    Boolean(draft.name.trim()) &&
    !nameProblem &&
    !instructionsProblem &&
    (mode === 'account'
      ? Boolean(dir && accountAgent) && !cliInvalid && !dataDirInvalid
      : Boolean(draft.path.trim()) && (custom || Boolean(known)));
  const add = async () => {
    const name = draft.name.trim();
    setBusy(true);
    setError('');
    try {
      if (mode === 'account')
        await api.addAgentConfigDir(
          name,
          account.agent,
          dir,
          cli || undefined,
          dataDir || undefined,
        );
      else
        await api.addTarget(
          name,
          draft.path.trim(),
          draft.agentPath.trim() || undefined,
          mode === 'custom' && instructions.path.trim()
            ? { path: instructions.path.trim(), import: instructions.import }
            : undefined,
          skills,
        );
      onAdded(name);
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  };
  const open = (next: typeof mode) => {
    setMode(next);
    setError('');
    setDraft({ name: '', path: '', agentPath: '' });
    setSkills(true);
    setInstructions({ path: '', import: false });
    setAccount({
      agent: accountAgents[0]?.name ?? '',
      dir: '',
      named: false,
      cli: '',
      dataDir: '',
    });
  };
  // The name follows the folder (~/.claude-work gives claude-work) until it is typed. A
  // folder named like the Agent's own (Muse's muse) takes the name of the one above it.
  const setDir = (value: string) => {
    setAccount({ ...account, dir: value });
    if (!account.named) {
      const parts = value
        .trim()
        .replace(/[\\/]+$/, '')
        .split(/[\\/]/);
      const own = accountAgent?.configDir?.split(/[\\/]/).pop();
      if (parts.length > 1 && parts[parts.length - 1] === own) parts.pop();
      const name = parts.pop()!.replace(/[^\w-]+/g, '-');
      setDraft({ ...draft, name: name.replace(/^[^a-z]+|-+$/gi, '') });
    }
  };

  const readsHint = (a: AvailableTarget) => {
    const from = targets.find((tg) => tg.name === a.readsFrom?.[0]);
    if (!from)
      return t('targets.add.readsFromHintShort', { name: a.name, from: a.readsFrom?.[0] ?? '' });
    return t(plural('targets.add.readsFromHint', from.linkedCount), {
      name: a.name,
      from: from.name,
      path: shortenHome(from.path),
      count: from.linkedCount,
    });
  };

  const row = (a: AvailableTarget, intro?: ReactNode) => {
    const on = !custom && draft.name === a.name;
    const reads = a.readsFrom?.length ? a.readsFrom : null;
    return (
      <div key={a.name} className="ss-r !block !p-0">
        <button
          type="button"
          role="radio"
          aria-checked={on}
          className="flex w-full items-center gap-3 px-4 py-2.5 text-left"
          onClick={() => {
            setDraft({ name: a.name, path: a.path, agentPath: a.agentPath ?? '' });
            setSkills(!reads);
          }}
          disabled={busy}
        >
          <AgentTile target={a.name} />
          <span className="flex min-w-0 flex-col">
            <span className="flex items-center gap-2">
              <span className="font-semibold">{targetDisplay(a.name)}</span>
              {reads && (
                <span className="ss-tag">{t('targets.add.readsTag', { target: reads[0] })}</span>
              )}
            </span>
            <bdi
              dir="ltr"
              className="max-w-full self-start truncate font-mono text-[12px] text-ink-3"
            >
              {shortenHome(a.path)}
            </bdi>
          </span>
          {on && (
            <span className="ml-auto grid h-[22px] w-[22px] shrink-0 place-items-center rounded-full bg-ink text-surface">
              <Check size={13} strokeWidth={3} />
            </span>
          )}
        </button>
        {intro && <div className="px-4 pb-3">{intro}</div>}
        <Reveal open={on} still>
          {on && (
            <div className="flex flex-col gap-3 px-4 pb-4 pt-0.5">
              <KnownTargetPanel
                tool={a}
                path={draft.path}
                agentPath={draft.agentPath}
                onPath={(path) => setDraft({ ...draft, path })}
                onAgentPath={(agentPath) => setDraft({ ...draft, agentPath })}
                skills={skills}
                onSkills={setSkills}
                skillsOff={reads ? readsHint(a) : t('targets.add.skillsOffValue')}
                mcpPath={mcpPaths[mcpClient(a.name)]}
                disabled={busy}
              />
            </div>
          )}
        </Reveal>
      </div>
    );
  };

  const title = t(
    {
      known: 'targets.add.title',
      custom: 'targets.add.customTitle',
      account: 'targets.add.accountTitle',
    }[mode],
  );
  const subtitle = t(
    {
      known: 'targets.add.subtitle',
      custom: 'targets.add.customSubtitle',
      account: 'targets.add.accountSubtitle',
    }[mode],
  );
  // The way to a tool that is not in the list.
  const elsewhere = (Icon: LucideIcon, to: 'custom' | 'account', hint: string) => (
    <div className="ss-list !shadow-none">
      <button
        type="button"
        className="ss-r link w-full !px-3.5 text-left"
        onClick={() => open(to)}
        disabled={busy}
      >
        <Icon size={18} className="shrink-0 text-ink-2" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="font-semibold">
            {t(to === 'custom' ? 'targets.add.customTitle' : 'targets.add.accountTitle')}
          </span>
          <span className="text-[12.5px] text-ink-3">{hint}</span>
        </span>
        <ChevronRight size={15} className="shrink-0 text-ink-3 rtl:-scale-x-100" />
      </button>
    </div>
  );
  const nameField = (
    <div className="ss-fld">
      <label htmlFor="target-name">{t('targets.add.name')}</label>
      <span className={`ss-inp ${nameProblem ? 'err' : ''}`}>
        <input
          id="target-name"
          autoFocus={mode === 'custom'}
          value={draft.name}
          onChange={(e) => {
            setDraft({ ...draft, name: e.target.value });
            setAccount({ ...account, named: true });
          }}
          placeholder={mode === 'account' ? `${account.agent}-work` : 'my-tool'}
          aria-invalid={Boolean(nameProblem) || undefined}
          aria-describedby={nameProblem ? 'target-name-problem' : undefined}
          disabled={busy}
        />
      </span>
      {nameProblem && (
        <span id="target-name-problem" className="hp !text-bad">
          {nameProblem}
        </span>
      )}
    </div>
  );
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={busy}
      ariaLabel={title}
      className="!max-w-[760px]"
    >
      <DialogHeader title={title} subtitle={subtitle} onClose={onClose} closeDisabled={busy} />
      <form
        id="add-target"
        className="db"
        onSubmit={(e) => {
          e.preventDefault();
          if (canAdd) void add();
        }}
      >
        {mode === 'account' ? (
          <AccountTargetForm
            agents={accountAgents}
            account={account}
            dir={dir}
            onAgent={(agent) => setAccount({ ...account, agent })}
            onDir={setDir}
            onCli={(cli) => setAccount({ ...account, cli })}
            onDataDir={(dataDir) => setAccount({ ...account, dataDir })}
            skillsPath={accountSkills}
            agentsPath={moved(accountAgent?.agentPath)}
            cliInvalid={cliInvalid}
            dataDirInvalid={dataDirInvalid}
            name={draft.name}
            nameField={nameField}
            disabled={busy}
          />
        ) : custom ? (
          <CustomTargetForm
            name={draft.name}
            nameField={nameField}
            path={draft.path}
            agentPath={draft.agentPath}
            instructions={instructions}
            instructionsExample={instructionsExample}
            problem={instructionsProblem && t(`instructions.setup.problem.${instructionsProblem}`)}
            skills={skills}
            projectMode={isProjectMode}
            onPath={(path) => setDraft({ ...draft, path })}
            onAgentPath={(agentPath) => setDraft({ ...draft, agentPath })}
            onInstructions={setInstructions}
            onSkills={setSkills}
            disabled={busy}
          />
        ) : (
          <>
            <span className="ss-inp">
              <Search size={15} className="shrink-0 text-ink-3" />
              <input
                autoFocus
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') e.preventDefault();
                }}
                placeholder={t(plural('targets.add.search', pool.length), { count: pool.length })}
                aria-label={t(plural('targets.add.search', pool.length), { count: pool.length })}
              />
            </span>
            <div
              className="ss-list max-h-[440px] overflow-y-auto !shadow-none"
              role="radiogroup"
              aria-label={t('targets.add.title')}
            >
              {shared && (
                <>
                  <div className="ss-gh text-ink-2">
                    <span className="flex-1">{t('targets.add.shared')}</span>
                  </div>
                  {row(
                    shared,
                    <div className="flex flex-col gap-1.5 pl-[44px] text-[13px] text-ink-2">
                      <span>{t('targets.add.sharedHint')}</span>
                      {(shared.readBy?.length ?? 0) > 0 && (
                        <span className="flex flex-wrap items-center gap-2">
                          {t('targets.add.sharedReadBy')}
                          <AgentStack
                            targets={shared.readBy!}
                            max={SHARED_ICONS}
                            size="sm"
                            role="img"
                            aria-label={shared.readBy!.join(', ')}
                            title={shared.readBy!.join(', ')}
                          />
                          {shared.readBy!.length > SHARED_ICONS && (
                            <span className="text-[12.5px] text-ink-3">
                              {t('targetDetail.skillsOff.readers.more', {
                                count: shared.readBy!.length - SHARED_ICONS,
                              })}
                            </span>
                          )}
                        </span>
                      )}
                    </div>,
                  )}
                </>
              )}
              {found.length > 0 && (
                <>
                  <div className="ss-gh text-ink-2">
                    <span className="flex-1">{t('targets.foundOnMachine')}</span>
                    <span className="text-ink-3">{found.length}</span>
                  </div>
                  {found.map((a) => row(a))}
                </>
              )}
              {others.length > 0 && (
                <>
                  <div className="ss-gh text-ink-2">
                    <span className="flex-1">{t('targets.add.allTools')}</span>
                    <span className="text-ink-3">{others.length}</span>
                  </div>
                  {shownOthers.map((a) => row(a))}
                  {shownOthers.length < others.length && (
                    <button
                      type="button"
                      className="ss-r !min-h-10 w-full text-[13px] text-ink-2 hover:text-ink"
                      onClick={() => setShowAll(true)}
                    >
                      <span className="flex-1 text-left">
                        {t(plural('targets.add.moreTools', others.length - shownOthers.length), {
                          count: others.length - shownOthers.length,
                        })}
                      </span>
                      <ChevronDown size={15} />
                    </button>
                  )}
                </>
              )}
              {matches.length === 0 && (
                <div className="ss-r text-[13px] text-ink-2">
                  {q
                    ? t('targets.add.noMatch', { query: query.trim() })
                    : t('targets.add.allAdded')}
                </div>
              )}
            </div>
            <div className="grid gap-2.5 sm:grid-cols-2">
              {elsewhere(FolderPlus, 'custom', t('targets.add.customLinkHint'))}
              {accountAgents.length > 0 &&
                elsewhere(Users, 'account', t('targets.add.accountLinkHint'))}
            </div>
          </>
        )}
        {error && (
          <div className="ss-note bad">
            <span className="flex-1">{error}</span>
          </div>
        )}
      </form>
      <div className="df">
        {custom ? (
          <Button variant="ghost" onClick={() => open('known')} disabled={busy}>
            <ArrowLeft size={15} />
            {t('targets.add.back')}
          </Button>
        ) : (
          <span className="text-[13px] text-ink-2">{t('targets.add.modeHint')}</span>
        )}
        <span className="flex-1" />
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button variant="primary" type="submit" form="add-target" loading={busy} disabled={!canAdd}>
          {!busy && <Plus size={15} />}
          {mode === 'custom' || !draft.name.trim()
            ? t('targets.addTarget')
            : t('targets.add.addNamed', { name: targetDisplay(draft.name.trim()) })}
        </Button>
      </div>
    </DialogShell>
  );
}
