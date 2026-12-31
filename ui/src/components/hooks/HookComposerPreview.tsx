/** The side of the composer that is only read: the hook in an example conversation, or its files. */
import { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Play, RotateCcw, Square, SquareTerminal, WandSparkles, Webhook } from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import type { HookMutation } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import { uniq } from '../../lib/uniq';
import AgentIcon from '../AgentIcon';
import AgentSelect from '../AgentSelect';
import AgentTile from '../AgentTile';
import Button from '../Button';
import IconButton from '../IconButton';
import SegmentedControl from '../SegmentedControl';
import HookCode, { pretty } from './HookCode';
import { MATCH, TOOLS } from './hookMoments';
import type { Tool } from './hookMoments';
import type { Draft } from './hookDraft';
import { RECIPES } from './hookRecipes';
import { sceneFor, type Scene } from './hookScenes';
import { TOOL_ICON, brief, rich } from './hookText';
import { agentOfKey, fileName, keyLabel } from './hooksView';

/** Whether a tool of the picture runs the hook, also when the tools were typed in by name. */
const covers = (
  d: Draft,
  accounts: Record<string, string>,
  tool: Tool,
  keys = Object.keys(d.at),
) => {
  if (!d.raw) {
    if (!d.tools.includes(tool)) return false;
    // With every tool ticked nothing is filtered; otherwise the Agent needs a name for this one.
    return (
      d.tools.length === TOOLS.length ||
      !keys.length ||
      keys.some((key) => MATCH[agentOfKey(accounts, key)]?.[tool])
    );
  }
  try {
    const re = new RegExp(`^(?:${d.raw})$`);
    return keys.some((key) =>
      (MATCH[agentOfKey(accounts, key)]?.[tool] ?? '')
        .replace(/[\^$()]/g, '')
        .split('|')
        .some((name) => name && re.test(name)),
    );
  } catch {
    return false;
  }
};

/** `at` is a place a hook can run; `pre:edit` is before that one tool. */
interface Line {
  id: string;
  at?: string;
  you?: string;
  say?: string;
  tool?: Tool;
  text?: string;
  /** The hook keeps this one from running. */
  stopped?: boolean;
  sys?: string;
  mark?: string;
}
const talkLines = (t: (key: string) => string, scene: Scene): Line[] => [
  { id: 'open', mark: t('hooks.compose.line.open') },
  { id: 'start', at: 'start' },
  { id: 'you', you: t(scene.you) },
  { id: 'send', at: 'send' },
  ...scene.tools.flatMap(([tool, text]) => [
    { id: `pre:${tool}`, at: 'pre' },
    { id: tool, tool, text, stopped: tool === 'run' && scene.id === 'blocked' },
    { id: `post:${tool}`, at: 'post' },
  ]),
  { id: 'say', say: t(scene.say) },
  { id: 'stop', at: 'stop' },
  { id: 'compact', at: 'compact' },
  { id: 'squeeze', mark: t('hooks.compose.line.compact') },
  { id: 'close', mark: t('hooks.compose.line.close') },
  { id: 'end', at: 'end' },
];
const GIT_LINES: Line[] = [
  { id: 'c', sys: 'git commit' },
  { id: 'pre-commit', at: 'pre-commit' },
  { id: 'commit-msg', at: 'commit-msg' },
  { id: 'p', sys: 'git push' },
  { id: 'pre-push', at: 'pre-push' },
  { id: 'l', sys: 'git pull' },
  { id: 'post-merge', at: 'post-merge' },
  { id: 's', sys: 'git switch' },
  { id: 'post-checkout', at: 'post-checkout' },
];

/** The ready-made guard around its message, which is in the dashboard's language. */
const GUARD = RECIPES.find((r) => r.id === 'guard')!.command.split('{message}');
const guards = (command: string) => command.startsWith(GUARD[0]) && command.endsWith(GUARD[1]);

const still = () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;

/** The same JSON, easier to read: short lists on one line and no escaped `>` or `&`. */
const tidy = (text: string) => {
  try {
    return pretty(JSON.parse(text));
  } catch {
    return text;
  }
};

/** The files sync would write for one Agent, rendered by the server. */
function NativeFiles({
  mutation,
  agent,
  neat,
}: {
  mutation: HookMutation;
  agent: string;
  neat: boolean;
}) {
  const t = useT();
  // Typing renders once it pauses, not on every letter.
  const text = JSON.stringify(mutation);
  const [settled, setSettled] = useState(text);
  useEffect(() => {
    const id = setTimeout(() => setSettled(text), 300);
    return () => clearTimeout(id);
  }, [text]);
  const view = useQuery({
    queryKey: queryKeys.hooksRender(settled),
    queryFn: () => hooksApi.render(JSON.parse(settled) as HookMutation),
    placeholderData: (previous) => previous,
  });
  if (view.error)
    return (
      <p className="text-[13px] text-bad [overflow-wrap:anywhere]" role="alert">
        {view.error.message}
      </p>
    );
  const files = (view.data?.rendered ?? []).filter((f) => f.target === agent);
  if (!view.data)
    return <p className="text-[13px] text-ink-2">{t('hooks.compose.file.loading')}</p>;
  return files.map((f, i) => (
    <div key={f.path ?? i} className="flex min-w-0 flex-col gap-2">
      {f.path && (
        <span className="flex min-w-0 items-center gap-2 text-ink-2">
          <AgentIcon target={agent} size={15} />
          <code className="min-w-0 font-mono text-xs [overflow-wrap:anywhere]">
            {shortenHome(f.path)}
          </code>
        </span>
      )}
      {f.error ? (
        <p className="text-[13px] text-bad [overflow-wrap:anywhere]">{f.error}</p>
      ) : (
        <HookCode
          text={neat && f.path?.endsWith('.json') ? tidy(f.content ?? '') : (f.content ?? '')}
          lang={
            f.path?.endsWith('.json')
              ? 'json'
              : f.path?.endsWith('gitconfig')
                ? 'ini'
                : fileName(f.path ?? '')
          }
        />
      )}
    </div>
  ));
}

interface Props {
  d: Draft;
  accounts: Record<string, string>;
  /** Moments picked, whichever Agent they belong to. */
  taken: string[];
  hint: string | null;
  /** Whether an Agent can run something at a moment. */
  runsAt: (agent: string, slot: string) => boolean;
  mutation: HookMutation;
}

export default function HookComposerPreview({ d, accounts, taken, hint, runsAt, mutation }: Props) {
  const t = useT();
  const [tab, setTab] = useState<'talk' | 'file'>('talk');
  const [peek, setPeek] = useState<string | null>(null);
  const [neat, setNeat] = useState(true);
  const box = useRef<HTMLDivElement>(null);
  const key = `${taken.join()}|${d.tools.join()}|${d.raw}|${tab}`;
  // A play belongs to what it was started on: changing the hook stops it.
  const [play, setPlay] = useState({ key, step: -1 });
  const step = play.key === key ? play.step : -1;
  const setStep = (next: number) => setPlay({ key, step: next });
  const [ran, setRan] = useState(false);

  const git = d.kind === 'git';
  const agents = Object.keys(d.at);
  const shownAgent = peek && agents.includes(peek) ? peek : agents[0];
  const hit = (l: Line, slot = l.at, keys?: string[]) =>
    Boolean(
      l.at &&
      l.at === slot &&
      (!l.id.includes(':') || covers(d, accounts, l.id.split(':')[1] as Tool, keys)),
    );
  const scene = sceneFor(
    taken,
    TOOLS.filter((tool) => covers(d, accounts, tool)),
    guards(d.command),
  );
  const lines = git ? GIT_LINES : talkLines(t, scene);
  const runs = lines.filter((l) => taken.includes(l.at ?? '') && hit(l));
  /** Where the moment pointed at would run: the same card, faint, while nothing plays. */
  const would =
    step < 0 ? lines.filter((l) => !runs.includes(l) && l.at === hint && hit(l, hint)) : [];
  // The play goes over what is said and done, and stops where the hook runs.
  const steps = lines.filter((l) => !l.at || runs.includes(l)).map((l) => l.id);
  const now = steps[step];
  // Agents that run it at different moments are counted apart: the sum is nobody's number.
  const each = agents.map(
    (a) =>
      [
        keyLabel(accounts, a),
        runs.filter((l) => d.at[a].includes(l.at!) && hit(l, l.at, [a])).length,
      ] as const,
  );
  const apart = uniq(each.map(([, n]) => n)).length > 1 ? each : [];
  const firing = runs.some((l) => l.id === now);
  const count = runs.filter((l) => steps.indexOf(l.id) <= step).length;

  // Slow enough to read each step: longest where the command runs.
  useEffect(() => {
    if (step < 0) return;
    const id = setTimeout(
      () => {
        if (step + 1 < steps.length) setPlay({ key, step: step + 1 });
        else {
          setPlay({ key, step: -1 });
          setRan(true);
        }
      },
      firing ? 1200 : 500,
    );
    return () => clearTimeout(id);
  }, [step, steps.length, firing, key]);

  // A short window follows the step being shown, or the moment just picked.
  const seen = useRef(taken);
  const added = runs.find((l) => !seen.current.includes(l.at!))?.id;
  useEffect(() => {
    const to = now ?? added;
    seen.current = taken;
    const el = to ? box.current?.querySelector<HTMLElement>(`[data-l="${to}"]`) : null;
    const b = box.current;
    if (!el || !b) return;
    const y = el.getBoundingClientRect();
    const r = b.getBoundingClientRect();
    if (y.top < r.top + 20 || y.bottom + 40 > r.bottom)
      b.scrollTo?.({
        top: b.scrollTop + y.top - r.top - r.height / 2,
        behavior: still() ? 'auto' : 'smooth',
      });
    // `taken` is compared through `key`, which changes with it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [now, key]);

  const label = d.note || brief(d.command) || t('hooks.compose.yourCommand');
  const cls = (id: string) =>
    step < 0 ? '' : now === id ? 'now' : steps.indexOf(id) > step ? 'later' : '';
  const line = (l: Line) => {
    if (l.at) {
      const on = runs.includes(l);
      const who = agents.filter((a) => (on ? d.at[a].includes(l.at!) : runsAt(a, l.at!)));
      return (
        <div
          key={l.id}
          data-l={l.id}
          aria-hidden={!on}
          className={`hc-gap ${on ? 'on' : ''} ${would.includes(l) ? 'hint' : ''} ${cls(l.id)}`}
        >
          <div>
            <div className={`hc-card ${now === l.id ? 'fire' : ''}`}>
              <span className="ss-cat hooks">
                <Webhook size={14} />
              </span>
              <span className={d.note ? '' : 'font-mono !text-[12.5px]'}>{label}</span>
              {!git && (
                <span className="ss-stack">
                  {who.map((a) => (
                    <AgentTile key={a} target={agentOfKey(accounts, a)} iconSize={13} />
                  ))}
                </span>
              )}
            </div>
          </div>
        </div>
      );
    }
    if (l.mark)
      return (
        <div key={l.id} data-l={l.id} className={`hc-mark ${cls(l.id)}`}>
          {l.mark}
        </div>
      );
    if (l.sys)
      return (
        <div key={l.id} data-l={l.id} className={`hc-tool ${cls(l.id)}`}>
          <SquareTerminal size={14} className="text-ink-3" />
          <code>{l.sys}</code>
        </div>
      );
    if (l.tool) {
      const Icon = TOOL_ICON[l.tool];
      return (
        <div key={l.id} data-l={l.id} className={`hc-tool ${cls(l.id)}`}>
          <Icon size={14} className="shrink-0 text-ink-3" />
          {t(`hooks.compose.tool.${l.tool}`)}
          {l.stopped ? <del key={l.text}>{l.text}</del> : <code key={l.text}>{l.text}</code>}
        </div>
      );
    }
    return (
      <div key={l.id} data-l={l.id} className={`hc-say ${l.you ? 'you' : ''} ${cls(l.id)}`}>
        {l.say && agents[0] && <AgentTile target={agentOfKey(accounts, agents[0])} size="md" />}
        <span key={l.you ?? l.say}>{l.you ?? l.say}</span>
      </div>
    );
  };

  return (
    <section className="r hc-see" aria-label={t('hooks.compose.preview')}>
      <div className="hc-top">
        <SegmentedControl
          value={tab}
          onChange={setTab}
          options={[
            { value: 'talk', label: t('hooks.compose.tab.talk') },
            { value: 'file', label: t('hooks.compose.tab.file') },
          ]}
        />
        <p className="hc-cap" role="status">
          {tab === 'file' ? null : step >= 0 ? (
            <>
              {rich(t(plural('hooks.compose.ran', count)), { count: <b>{count}</b> })}
              <span>{t('hooks.compose.pretend')}</span>
            </>
          ) : would.length ? (
            rich(t(plural('hooks.compose.wouldRun', would.length)), {
              count: <b>{would.length}</b>,
            })
          ) : !taken.length ? (
            t('hooks.compose.pickToSee')
          ) : apart.length ? (
            apart.map(([agent, n], i) => (
              <span key={agent} className="!ml-0 !text-[13px] !text-inherit">
                {i > 0 && t('hooks.compose.sep')}
                {rich(t(plural('hooks.compose.times', n)), { agent, count: <b>{n}</b> })}
              </span>
            ))
          ) : (
            rich(
              t(plural(git ? 'hooks.compose.runsInGit' : 'hooks.compose.runsInTalk', runs.length)),
              {
                count: <b>{runs.length}</b>,
              },
            )
          )}
        </p>
        {tab === 'talk' ? (
          <Button
            size="sm"
            variant="secondary"
            disabled={!taken.length}
            onClick={() => setStep(step >= 0 ? -1 : 0)}
          >
            {step >= 0 ? <Square size={14} /> : ran ? <RotateCcw size={14} /> : <Play size={14} />}
            {t(
              step >= 0
                ? 'hooks.compose.stop'
                : ran
                  ? 'hooks.compose.replay'
                  : 'hooks.compose.play',
            )}
          </Button>
        ) : (
          <>
            {d.kind === 'talk' && shownAgent && d.command.trim() && taken.length > 0 && (
              <IconButton
                icon={<WandSparkles size={15} />}
                label={t('hooks.format')}
                aria-pressed={neat}
                className="aria-pressed:bg-link-bg aria-pressed:text-ink"
                onClick={() => setNeat(!neat)}
              />
            )}
            {agents.length > 1 && (
              <AgentSelect
                size="sm"
                align="end"
                ariaLabel={t('hooks.compose.file.whose')}
                value={shownAgent}
                onChange={setPeek}
                agents={agents.map((a) => ({ value: a, label: keyLabel(accounts, a) }))}
              />
            )}
          </>
        )}
      </div>
      {tab === 'talk' ? (
        <div ref={box} className={`hc-talk ${git ? 'git' : ''} ${step >= 0 ? 'playing' : ''}`}>
          <div>{lines.map(line)}</div>
        </div>
      ) : (
        <div className="hc-file-view">
          {shownAgent && d.command.trim() && taken.length ? (
            <NativeFiles mutation={mutation} agent={shownAgent} neat={neat} />
          ) : (
            <p className="text-[13px] text-ink-2">{t('hooks.compose.file.empty')}</p>
          )}
        </div>
      )}
    </section>
  );
}
