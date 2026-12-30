import { useEffect, useRef, useState, type ReactNode } from 'react';
import {
  AlertCircle,
  ChevronRight,
  FilePen,
  FileText,
  Play,
  Plus,
  RefreshCw,
  Repeat,
  RotateCcw,
  Square,
  SquareTerminal,
  type LucideIcon,
} from 'lucide-react';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentSelect from '../AgentSelect';
import AgentTile from '../AgentTile';
import Button from '../Button';
import CopyButton from '../CopyButton';
import EmptyState from '../EmptyState';
import PageHeader from '../PageHeader';
import { useStepMove } from '../../hooks/useStepMove';
import { countIn, runsNow, slotName, slotWhat, uniq, removableLost } from './hooksBoardData';
import { WALK, type Col, type Slot } from './hookMoments';
import { brokenHooks, type HookOwner, type ModelHook } from './hooksModel';
import { agentOfKey, isCodeAgent, keyLabel, rootName } from './hooksView';

/** Said under an Agent's name when it needs something before its hooks run. */
const NOTES = ['claude', 'codex', 'git', 'opencode', 'pi', 'omp', 'amp'];
/** Whether an Agent has moments on the conversation line. */
const talks = (agent: string) => agent !== 'git' && !isCodeAgent(agent);

/** What a sync would write, and the way to add one; beside the title of the page it stands on. */
interface Shared {
  pending: number;
  onSync: () => void;
  onNew: () => void;
}

/** A page of its own, or a smaller head under the project's title and tabs. */
function Top({
  project,
  title,
  crumbs,
  subtitle,
  actions,
}: {
  project: boolean;
  title: string;
  crumbs: { label: string; onClick?: () => void }[];
  subtitle?: ReactNode;
  actions?: ReactNode;
}) {
  if (!project)
    return <PageHeader title={title} crumbs={crumbs} subtitle={subtitle} actions={actions} />;
  return (
    <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <h2 className="flex flex-wrap items-baseline gap-2 text-[15px] font-semibold">
          {crumbs.map((c, i) => (
            <span key={i} className="contents">
              {i > 0 && <ChevronRight size={14} className="self-center text-ink-3" />}
              {c.onClick ? (
                <button
                  type="button"
                  className="font-normal text-ink-2 hover:text-ink"
                  onClick={c.onClick}
                >
                  {c.label}
                </button>
              ) : (
                c.label
              )}
            </span>
          ))}
        </h2>
        {subtitle && <span className="text-[13px] text-ink-2">{subtitle}</span>}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2.5">{actions}</div>}
    </div>
  );
}

const TOOL_ROWS: [LucideIcon, 'read' | 'edit' | 'run', string][] = [
  [FileText, 'read', 'login.ts'],
  [FilePen, 'edit', 'login.ts'],
  [SquareTerminal, 'run', 'npm test'],
];

/** One conversation from top to bottom: what is said on the left, what runs by itself at that point on the right. */
function Line({ at, now, none }: { at: (c: Col) => ReactNode; now?: Col; none: string }) {
  const t = useT();
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!now) return;
    const still = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    box.current
      ?.querySelector(`[data-c="${now}"]`)
      ?.scrollIntoView?.({ block: 'nearest', behavior: still ? 'auto' : 'smooth' });
  }, [now]);
  const step = now ? (WALK as readonly Slot[]).indexOf(now) : -1;
  const later = (c: Col) => (now && (WALK as readonly Slot[]).indexOf(c) > step ? 'later' : '');
  const scene = (c: Col, body: ReactNode, cls = '') => (
    <div className={`hv-scene ${cls} ${later(c)}`}>{body}</div>
  );
  const moment = (c: Col) => {
    const cards = at(c);
    return (
      <section
        data-c={c}
        className={`hv-mo ${cards ? 'has' : ''} ${now === c ? 'now' : ''} ${later(c)}`}
        aria-label={slotName(t, c)}
      >
        <div className="hv-mo-h">
          <h3>{slotName(t, c)}</h3>
          <span>{cards ? slotWhat(t, c) : none}</span>
        </div>
        {cards && <div className="hv-mo-b">{cards}</div>}
      </section>
    );
  };
  return (
    <div ref={box} className="hv-talkbox">
      <div className="hv-talk">
        {scene('start', <small>{t('hooks.board.line.open')}</small>, 'mid')}
        {moment('start')}
        {scene('send', <p className="you">{t('hooks.board.line.ask')}</p>)}
        {moment('send')}
        {scene(
          'pre',
          <div className="hv-tools">
            <b>
              <Repeat size={12} />
              {t('hooks.board.loop.tool')}
            </b>
            {TOOL_ROWS.map(([Icon, tool, on]) => (
              <span key={tool}>
                <Icon size={14} />
                {t(`hooks.board.tool.${tool}`)}
                <code>{on}</code>
              </span>
            ))}
          </div>,
          'two',
        )}
        {moment('pre')}
        {moment('post')}
        {scene('stop', <p>{t('hooks.board.line.done')}</p>)}
        {moment('stop')}
        {scene('end', <small>{t('hooks.board.line.close')}</small>, 'mid')}
        {moment('end')}
      </div>
    </div>
  );
}

/** A path or command in a sunken strip with a copy button. */
function PathLine({ text }: { text: string }) {
  const t = useT();
  return (
    <div className="flex items-center gap-1 rounded-[var(--r-inner)] bg-sunken py-1.5 pl-3 pr-1">
      <code className="min-w-0 flex-1 font-mono text-xs [overflow-wrap:anywhere]">
        {shortenHome(text)}
      </code>
      <CopyButton value={text} title={t('mcp.copyPath')} copiedLabel={t('mcp.copied')} />
    </div>
  );
}

interface Props extends Shared {
  hooks: ModelHook[];
  owners: HookOwner[];
  accounts: Record<string, string>;
  /** Set on a project's tab. */
  project: boolean;
  /** The owner whose page is open. */
  sel: string | null;
  setSel: (id: string | null) => void;
  /** Set while one Agent is looked at on its own. */
  only: string | null;
  setOnly: (key: string | null) => void;
  fresh: string[];
  /** Config file per target. */
  paths: Record<string, string>;
  /** Offered while Codex may be holding written hooks back. */
  onTrust?: () => void;
  onFix: (owner: HookOwner) => void;
  onRemoveHooks: (hooks: ModelHook[]) => void;
  /** A program's or hook's own page: its buttons, its notes and what is known about it. */
  actions: (owner: HookOwner) => ReactNode;
  trouble: (owner: HookOwner) => ReactNode;
  facts: (owner: HookOwner) => ReactNode;
  /** The main page's header, notes and footer. */
  header: (actions: ReactNode, subtitle: string) => ReactNode;
  more: ReactNode;
  news: ReactNode;
  notes: ReactNode;
  foot: ReactNode;
  emptyAction: ReactNode;
}

export default function HooksCanvas({
  hooks: every,
  owners,
  accounts,
  project,
  sel,
  setSel,
  only,
  setOnly,
  fresh,
  paths,
  pending,
  onSync,
  onNew,
  onTrust,
  onFix,
  onRemoveHooks,
  actions,
  trouble,
  facts,
  header,
  more,
  news,
  notes,
  foot,
  emptyAction,
}: Props) {
  const t = useT();
  const [near, setNear] = useState<string | null>(null);
  const [one, setOne] = useState('');
  const hooks = only ? every.filter((h) => h.key === only) : every;
  const none = !hooks.length;
  const countOn = (key: string) => every.filter((h) => h.key === key).length;
  // The filter lists only the Agents with a hook here, and lets go of one whose last hook was removed.
  const has = uniq(every.map((h) => h.key)).sort((a, b) => countOn(b) - countOn(a));
  const pick = !only && has.includes(one) ? one : '';
  const seen = pick ? hooks.filter((h) => h.key === pick) : hooks;
  const [step, setStep] = useState(-1);
  const [played, setPlayed] = useState(false);
  useEffect(() => {
    if (step < 0) return;
    const id = setTimeout(() => {
      if (step + 1 < WALK.length) setStep(step + 1);
      else {
        setStep(-1);
        setPlayed(true);
      }
    }, 1900);
    return () => clearTimeout(id);
  }, [step]);
  const now = step >= 0 ? (WALK[step] as Col) : undefined;
  const owner = owners.find((o) => o.id === sel && (o.mine || every.some((h) => h.owner === o.id)));
  const move = useStepMove(owner ? 2 : only ? 1 : 0);
  const enter = move ? `hv-page ${move}` : 'animate-page-in';
  const goTo = (key: string | null) => {
    setNear(null);
    setStep(-1);
    setOnly(key);
  };
  const open = (id: string | null) => {
    setNear(null);
    setStep(-1);
    setSel(id);
    window.scrollTo?.(0, 0);
  };
  const lost = (id: string) => brokenHooks((owner ? every : hooks).filter((h) => h.owner === id));
  const ofAgents = (list: ModelHook[]) => uniq(list.map((h) => h.key));
  const label = (key: string) => keyLabel(accounts, key);

  if (owner) {
    const own = every.filter((h) => h.owner === owner.id);
    const gone = lost(owner.id);
    const removable = removableLost(owner, gone);
    // Code files load at start and have no moment of their own: they are named below.
    const rest = own.filter((h) => h.slot === 'other' || h.slot === 'compact' || h.slot === 'git');
    const title = owner.note || owner.name;
    return (
      <div key="one" className={`${project ? 'flex flex-col gap-5' : 'ss-wrap'} ${enter}`}>
        <Top
          project={project}
          title={title}
          crumbs={[
            { label: t('hooks.title'), onClick: () => goTo(null) },
            ...(only ? [{ label: label(only), onClick: () => open(null) }] : []),
            { label: title },
          ]}
          subtitle={
            owner.note ? (
              <code className="font-mono text-[13px]">{owner.name}</code>
            ) : (
              countIn(t, own.length, ofAgents(own).length)
            )
          }
          actions={actions(owner)}
        />
        {gone.length > 0 && (
          <div className="ss-note bad items-center">
            <AlertCircle size={16} />
            <span className="min-w-0 flex-1">
              {t(plural('hooks.board.lost', gone.length), { count: gone.length })}
            </span>
            {removable.length > 0 && (
              <Button size="sm" variant="secondary" onClick={() => onRemoveHooks(removable)}>
                {t(plural('hooks.board.removeThese', removable.length), {
                  count: removable.length,
                })}
              </Button>
            )}
          </div>
        )}
        {trouble(owner)}
        <section className="hv-board">
          <Line
            none={t('hooks.board.willNotRun')}
            at={(c) => {
              const list = own.filter((h) => h.slot === c);
              return list.length
                ? ofAgents(list).map((key) => (
                    <div key={key} className="hv-agent">
                      <AgentTile target={agentOfKey(accounts, key)} size="md" />
                      <span className="min-w-0 truncate">{label(key)}</span>
                    </div>
                  ))
                : null;
            }}
          />
          {rest.length > 0 && (
            <div className="hv-also">
              <h3>{t('hooks.board.slot.other')}</h3>
              {ofAgents(rest).map((key) => (
                <p key={key}>
                  <AgentTile target={agentOfKey(accounts, key)} size="md" />
                  <b>{label(key)}</b>
                  <span>
                    {rest
                      .filter((h) => h.key === key)
                      .map((h) => h.event)
                      .join(t('hooks.board.listSep'))}
                  </span>
                </p>
              ))}
            </div>
          )}
        </section>
        {facts(owner)}
      </div>
    );
  }

  const live = (o: HookOwner, c?: Slot) =>
    (c ? seen : hooks).some((h) => h.owner === o.id && (!c || h.slot === c) && runsNow(h));
  const card = (o: HookOwner, list: ModelHook[], c: Slot) => {
    const gone = brokenHooks(list).length > 0;
    const word = o.problem
      ? 'hooks.fix.needed'
      : o.blocked
        ? 'hooks.board.state.blocked'
        : gone
          ? 'hooks.board.state.missing'
          : o.off
            ? 'hooks.disabled'
            : o.conflicts.length
              ? 'hooks.board.state.conflict'
              : list.some((h) => h.state === 'wait')
                ? 'hooks.board.state.wait'
                : list.some((h) => h.state === 'leaving')
                  ? 'hooks.board.state.leaving'
                  : list.some((h) => h.state === 'held')
                    ? 'hooks.board.state.held'
                    : '';
    const state = word ? t(word) : !project && o.project ? rootName(o.project) : '';
    const fire = now === c && live(o, c);
    return (
      <button
        key={o.id}
        type="button"
        className={`hv-card ${near === o.id || fresh.includes(o.id) ? 'near' : ''} ${o.off ? 'off' : ''} ${fire ? 'fire' : ''}`}
        onMouseMove={() => {
          if (near !== o.id) setNear(o.id);
        }}
        onMouseLeave={() => setNear(null)}
        onFocus={() => setNear(o.id)}
        onBlur={() => setNear(null)}
        onClick={() => open(o.id)}
      >
        <span className="min-w-0 flex-1">
          <b>{o.note || o.name}</b>
          {state && (
            <small
              className={
                fire ? '' : o.problem || gone ? 'text-bad' : o.conflicts.length ? 'text-warn' : ''
              }
            >
              {state}
            </small>
          )}
        </span>
        {!only && !pick && (
          <span className="ss-stack">
            {ofAgents(list).map((key) => (
              <AgentTile
                key={key}
                target={agentOfKey(accounts, key)}
                iconSize={13}
                title={label(key)}
              />
            ))}
          </span>
        )}
      </button>
    );
  };
  const under = (c: Slot) =>
    owners
      .filter((o) => seen.some((h) => h.owner === o.id && h.slot === c))
      .map((o) =>
        card(
          o,
          seen.filter((h) => h.owner === o.id && h.slot === c),
          c,
        ),
      );
  /** Git and the Agents that load code files have no moments on the conversation line. */
  const chat = !pick || talks(agentOfKey(accounts, pick));
  // A hook no Agent is named for runs at no moment, and still has to be reachable.
  const idle = pick ? [] : owners.filter((o) => o.mine && !every.some((h) => h.owner === o.id));
  const other = [
    ...under('compact'),
    ...under('git'),
    ...under('code'),
    ...under('other'),
    ...(only ? [] : idle.map((o) => card(o, [], 'other'))),
  ];
  const broken = owners.filter((o) => lost(o.id).length);
  const held = owners.find((o) => o.problem);
  const running = now ? owners.filter((o) => live(o, now)).length : 0;
  const acts = (
    <>
      {pending > 0 && (
        <Button
          variant="secondary"
          onClick={() => {
            setStep(-1);
            onSync();
          }}
        >
          <RefreshCw size={15} />
          {t('hooks.syncButton')}
        </Button>
      )}
      <Button
        variant="primary"
        onClick={() => {
          setStep(-1);
          onNew();
        }}
      >
        <Plus size={15} />
        {t('hooks.add')}
      </Button>
    </>
  );
  const trust = onTrust && (
    <Button variant="secondary" onClick={onTrust}>
      {t('hooks.codexTrust.button')}
    </Button>
  );

  if (only) {
    const agent = agentOfKey(accounts, only);
    const file = paths[only] && (
      <div className="hv-fact">
        <b>{t(talks(agent) ? 'hooks.board.configFile' : 'hooks.board.fileLocation')}</b>
        <PathLine text={paths[only]} />
      </div>
    );
    const onLine = talks(agent);
    return (
      <div key={only} className={`${project ? 'flex flex-col gap-5' : 'ss-wrap'} ${enter}`}>
        <Top
          project={project}
          title={label(only)}
          crumbs={[{ label: t('hooks.title'), onClick: () => goTo(null) }, { label: label(only) }]}
          subtitle={
            NOTES.includes(agent)
              ? t(`hooks.board.note.${agent}`)
              : none
                ? undefined
                : t(plural('hooks.board.hookCount', hooks.length), { count: hooks.length })
          }
          actions={
            <>
              {agent === 'codex' && trust}
              {!none && acts}
            </>
          }
        />
        {none ? (
          <EmptyState
            title={t('hooks.board.agentEmpty', { agent: label(only) })}
            action={
              <Button variant="primary" onClick={onNew}>
                <Plus size={15} />
                {t('hooks.add')}
              </Button>
            }
          />
        ) : onLine ? (
          <section className="hv-board">
            <Line
              none={t('hooks.board.noHook')}
              at={(c) => {
                const list = under(c);
                return list.length ? list : null;
              }}
            />
            {other.length > 0 && (
              <div className="hv-rest">
                <h3>{t('hooks.board.slot.other')}</h3>
                <div className="hv-mo-b">{other}</div>
              </div>
            )}
          </section>
        ) : (
          <section className="ss-list hv-facts">
            {uniq(hooks.map((h) => h.owner)).map((id) => {
              const o = owners.find((x) => x.id === id);
              return (
                <button key={id} type="button" className="hv-fact link" onClick={() => open(id)}>
                  <b>{o?.note || o?.name}</b>
                  <span className="hv-names">
                    {hooks
                      .filter((h) => h.owner === id)
                      .map((h) => (
                        <code key={h.id}>{h.event}</code>
                      ))}
                  </span>
                </button>
              );
            })}
            {file}
          </section>
        )}
        {(none || onLine) && file && <section className="ss-list hv-facts">{file}</section>}
      </div>
    );
  }

  const running0 = owners.filter((o) => live(o)).length;
  const sub = none
    ? t('hooks.board.sub.empty')
    : project
      ? t('hooks.board.sub.project')
      : t(plural('hooks.board.sub.talk', running0), { count: running0 });
  const headActions = (
    <span className="flex flex-wrap items-center gap-2.5">
      {more}
      {trust}
      {acts}
    </span>
  );
  return (
    <div key="all" className={`${project ? 'flex flex-col gap-5' : 'ss-wrap'} ${enter}`}>
      {project ? (
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="flex-1 text-[13px] text-ink-2">{sub}</span>
          {headActions}
        </div>
      ) : (
        header(headActions, sub)
      )}
      {news}
      {notes}
      {held && (
        <div className="ss-note bad items-center">
          <AlertCircle size={16} />
          <span className="min-w-0 flex-1">{t('hooks.board.heldNote', { name: held.name })}</span>
          <Button size="sm" variant="secondary" onClick={() => onFix(held)}>
            {t('hooks.fix.show')}
          </Button>
        </div>
      )}
      {broken.map((o) => (
        <div key={o.id} className="ss-note bad items-center">
          <AlertCircle size={16} />
          <span className="min-w-0 flex-1">
            {t(plural('hooks.board.brokenNote', lost(o.id).length), {
              name: o.name,
              count: lost(o.id).length,
            })}
          </span>
          <Button size="sm" variant="secondary" onClick={() => open(o.id)}>
            {t('hooks.board.handle')}
          </Button>
        </div>
      ))}
      {none ? (
        emptyAction
      ) : (
        <section className="hv-board">
          <div className="hv-top">
            <p role="status">
              {now ? (
                <>
                  <b>{t(`hooks.board.scene.${now}`)}</b>
                  <span>
                    {running
                      ? t(plural('hooks.board.willRun', running), { count: running })
                      : t('hooks.board.nothingRuns')}
                  </span>
                </>
              ) : (
                <b>{t(chat ? 'hooks.board.talk' : 'hooks.board.slot.other')}</b>
              )}
            </p>
            {has.length > 1 && (
              <AgentSelect
                size="sm"
                align="end"
                className="w-[168px] shrink-0"
                ariaLabel={t('hooks.board.filterAgent')}
                value={pick}
                onChange={(key) => {
                  setStep(-1);
                  setOne(key);
                }}
                agents={[
                  { value: '', label: t('hooks.board.allAgents') },
                  ...has.map((key) => ({
                    value: key,
                    label: label(key),
                    trailing: t(plural('hooks.board.hookCount', countOn(key)), {
                      count: countOn(key),
                    }),
                  })),
                ]}
              />
            )}
            {pick && (
              <Button size="sm" variant="ghost" onClick={() => goTo(pick)}>
                {t('hooks.board.openAgent', { agent: label(pick) })}
              </Button>
            )}
            {chat && (
              <Button size="sm" variant="secondary" onClick={() => setStep(step >= 0 ? -1 : 0)}>
                {step >= 0 ? (
                  <Square size={14} />
                ) : played ? (
                  <RotateCcw size={14} />
                ) : (
                  <Play size={14} />
                )}
                {t(
                  step >= 0
                    ? 'hooks.board.stop'
                    : played
                      ? 'hooks.board.replay'
                      : 'hooks.board.play',
                )}
              </Button>
            )}
          </div>
          {chat && (
            <Line
              now={now}
              none={t('hooks.board.noHook')}
              at={(c) => {
                const list = under(c);
                return list.length ? list : null;
              }}
            />
          )}
          {other.length > 0 && (
            <div className={chat ? 'hv-rest' : ''}>
              {chat && <h3>{t('hooks.board.slot.other')}</h3>}
              <div className="hv-mo-b">{other}</div>
            </div>
          )}
        </section>
      )}
      {foot}
    </div>
  );
}
