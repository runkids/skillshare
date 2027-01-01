import { type ReactNode } from 'react';
import { AlertCircle, ArrowLeft, ChevronRight, Plus, RefreshCw } from 'lucide-react';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { uniq } from '../../lib/uniq';
import AgentIcon from '../AgentIcon';
import AgentTile from '../AgentTile';
import Button from '../Button';
import {
  Mark,
  OwnerButtons,
  OwnerNotes,
  OwnerSwitch,
  RunsChart,
  type OwnerHandlers,
  type RunLog,
} from './HookOwnerParts';
import {
  countIn,
  destName,
  ownerState,
  ownerTitle,
  runsNow,
  slotName,
  whenAll,
  removableLost,
} from './hooksBoardData';
import type { Slot } from './hookMoments';
import { brokenHooks, missingFiles, sumRuns, type HookOwner, type ModelHook } from './hooksModel';
import { agentOfKey, keyLabel } from './hooksView';

/** Rows of the panel light their lines on the canvas while pointed at. */
type Near = (ids: string[]) => void;
const points = (near: Near, hooks: ModelHook[]) => {
  const on = () => near(hooks.map((h) => h.id));
  const off = () => near([]);
  return { onMouseEnter: on, onMouseLeave: off, onFocus: on, onBlur: off };
};

const Part = ({ children }: { children: ReactNode }) => (
  <div className="flex flex-col gap-2.5 px-4 py-3.5 [border-top:var(--sep)]">{children}</div>
);

function Row({
  mark,
  title,
  detail,
  end,
  bad,
  dim,
  onClick,
  near,
  hooks,
}: {
  mark: ReactNode;
  title: ReactNode;
  detail: ReactNode;
  end?: ReactNode;
  bad?: boolean;
  dim?: boolean;
  onClick: () => void;
  near: Near;
  hooks: ModelHook[];
}) {
  return (
    <button
      type="button"
      className="flex w-full items-center gap-2.5 px-4 py-2.5 text-left [border-top:var(--sep)] hover:bg-sunken"
      onClick={onClick}
      {...points(near, hooks)}
    >
      {mark}
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <b className={`truncate text-[13px] font-semibold ${dim ? 'text-ink-3' : ''}`}>{title}</b>
        <span className="truncate text-xs text-ink-2">{detail}</span>
      </span>
      {end && (
        <span className={`shrink-0 text-xs tabular-nums ${bad ? 'text-bad' : 'text-ink-3'}`}>
          {end}
        </span>
      )}
      <ChevronRight size={14} className="shrink-0 text-ink-3" />
    </button>
  );
}

interface Common {
  accounts: Record<string, string>;
  owners: HookOwner[];
  log: RunLog;
  near: Near;
  /** Reads these hooks over the page, while the canvas stays as it is. */
  onRead: (hooks: ModelHook[]) => void;
}

/** Everything one Agent, or one project, runs. */
export function AgentPanel({
  dest,
  hooks,
  path,
  accounts,
  owners,
  near,
  onRead,
  onAdd,
  trust,
}: Common & {
  dest: string;
  /** The hooks under this card. */
  hooks: ModelHook[];
  path?: string;
  onAdd?: () => void;
  trust?: ReactNode;
}) {
  const t = useT();
  const project = dest.startsWith('p:');
  const name = destName(accounts, dest);
  return (
    <>
      <div className="flex items-center gap-3 px-4 py-3.5">
        <Mark agent={project ? dest : agentOfKey(accounts, dest)} />
        <span className="flex min-w-0 flex-col gap-0.5">
          <h3 className="text-[15px] font-semibold">{name}</h3>
          {path && (
            <code className="font-mono text-xs text-ink-3 [overflow-wrap:anywhere]">
              {shortenHome(path)}
            </code>
          )}
        </span>
      </div>
      {!hooks.length && (
        <p className="px-4 py-3.5 text-[13px] text-ink-2 [border-top:var(--sep)]">
          {t('hooks.board.noHooksYet')}
        </p>
      )}
      {uniq(hooks.map((h) => h.owner)).map((id) => {
        const owner = owners.find((o) => o.id === id);
        if (!owner) return null;
        const own = hooks.filter((h) => h.owner === id);
        const lost = brokenHooks(own).length > 0;
        const state = ownerState(owner, own);
        return (
          <Row
            key={id}
            mark={<Mark owner={owner} />}
            title={ownerTitle(owner)}
            detail={whenAll(t, own)}
            end={state.key && t(state.key)}
            bad={lost}
            onClick={() => onRead(own)}
            near={near}
            hooks={own}
          />
        );
      })}
      {trust && <Part>{trust}</Part>}
      {onAdd && !project && (
        <div className="hb-foot flex justify-end px-4 py-3 [border-top:var(--sep)]">
          <Button size="sm" variant="secondary" onClick={onAdd}>
            <Plus size={14} />
            {t('hooks.board.addTo', { agent: name })}
          </Button>
        </div>
      )}
    </>
  );
}

/** Everything that runs at one moment. */
export function MomentPanel({
  slot,
  hooks,
  accounts,
  owners,
  log,
  near,
  onRead,
}: Common & { slot: Slot; hooks: ModelHook[] }) {
  const t = useT();
  const slow = (h: ModelHook) => log.runs?.hooks[h.id]?.p50 ?? -1;
  const byTime = [...hooks].sort((a, b) => slow(b) - slow(a));
  const running = hooks.filter(runsNow);
  const summary = !hooks.length
    ? t('hooks.board.moment.none')
    : uniq(running.map((h) => h.key))
        .map((key) => {
          const count = running.filter((h) => h.key === key).length;
          return t(plural('hooks.board.moment.agentRuns', count), {
            agent: keyLabel(accounts, key),
            count,
          });
        })
        .join(t('hooks.board.listSep')) ||
      // One still to be synced says so in its own row.
      (hooks.some((h) => h.state === 'wait') ? '' : t('hooks.board.moment.nothing'));
  return (
    <>
      <div className="flex items-center gap-3 px-4 py-3.5">
        <Mark slot={slot} />
        <span className="flex min-w-0 flex-col gap-0.5">
          <h3 className="text-[15px] font-semibold">{slotName(t, slot)}</h3>
          {summary && <span className="text-[13px] text-ink-2">{summary}</span>}
        </span>
      </div>
      {uniq(byTime.map((h) => `${h.owner}\t${h.key}`)).map((k) => {
        const own = byTime.filter((h) => `${h.owner}\t${h.key}` === k);
        const hook = own[0];
        const owner = owners.find((o) => o.id === hook.owner);
        if (!owner) return null;
        const lost = brokenHooks(own).length > 0;
        const state = ownerState(owner, own);
        const run = sumRuns(own, log.runs);
        return (
          <Row
            key={k}
            mark={<Mark owner={owner} />}
            title={ownerTitle(owner)}
            dim={owner.off}
            detail={
              <span className="flex min-w-0 items-center gap-1.5">
                <AgentIcon target={hook.agent} size={13} />
                <span className="truncate">
                  {keyLabel(accounts, hook.key)}
                  {own.length > 1 &&
                    ` · ${t(plural('hooks.board.hookCount', own.length), { count: own.length })}`}
                </span>
              </span>
            }
            end={state.key ? t(state.key) : run && t('hooks.board.runs.usual', { p50: run.p50 })}
            bad={lost}
            onClick={() => onRead(own)}
            near={near}
            hooks={own}
          />
        );
      })}
    </>
  );
}

/** One hook or program, or what of it runs at one moment. */
export function OwnerPanel({
  owner,
  slot,
  hooks,
  accounts,
  log,
  near,
  onRead,
  on,
  onAll,
  onProject,
  onSync,
}: Common & {
  owner: HookOwner;
  slot?: Slot;
  /** The owner's hooks shown: all of them, or those of the moment. */
  hooks: ModelHook[];
  on: OwnerHandlers;
  onAll: () => void;
  onProject?: (root: string) => void;
  onSync: () => void;
}) {
  const t = useT();
  const lost = brokenHooks(hooks);
  const files = uniq(hooks.map((h) => h.path));
  const count = hooks.length;
  const under = owner.note
    ? owner.name
    : slot
      ? t(plural('hooks.board.hookCount', count), { count })
      : countIn(t, count, uniq(hooks.map((h) => h.key)).length);
  const claude = hooks.some((h) => h.agent === 'claude');
  const waits = !owner.off && hooks.every((h) => h.state === 'wait');
  const why = owner.off
    ? t('hooks.board.runs.off')
    : waits
      ? t('hooks.board.runs.wait')
      : !claude
        ? t('hooks.board.runs.onlyClaude')
        : undefined;
  return (
    <>
      <div className="flex items-center gap-3 px-4 py-3.5">
        <Mark owner={owner} />
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <h3 className="text-[15px] font-semibold [overflow-wrap:anywhere]">
            {ownerTitle(owner)}
            {slot && <span className="font-normal text-ink-3"> · {slotName(t, slot)}</span>}
          </h3>
          <span className={owner.note ? 'font-mono text-xs text-ink-3' : 'text-[13px] text-ink-2'}>
            {under}
          </span>
        </span>
        {/* Room for the panel's close button. */}
        <span className="me-8">
          <OwnerSwitch owner={owner} on={on} />
        </span>
      </div>
      {!slot &&
        (owner.problem ||
          owner.hooks.some((h) => h.state === 'held' && h.reason) ||
          owner.conflicts.length > 0 ||
          owner.blocked ||
          owner.other ||
          (owner.mine && !owner.entry)) && (
          <Part>
            <OwnerNotes owner={owner} on={on} />
          </Part>
        )}
      {lost.length > 0 && !slot && (
        <div className="flex flex-col gap-2.5 px-4 pb-4">
          <span className="flex gap-2 text-[13px] font-semibold text-bad">
            <AlertCircle size={15} className="mt-0.5 shrink-0" />
            {t(plural('hooks.board.lost', lost.length), { count: lost.length })}
          </span>
          {missingFiles(lost).map((file) => (
            <code
              key={file}
              className="pl-[23px] font-mono text-xs text-ink-2 [overflow-wrap:anywhere]"
            >
              {shortenHome(file)}
            </code>
          ))}
          {removableLost(owner, lost).length > 0 && (
            <Button
              size="sm"
              variant="secondary"
              className="ml-[23px] self-start"
              onClick={() =>
                owner.mine
                  ? on.onRemove(owner)
                  : on.onDrop(
                      owner,
                      removableLost(owner, lost).map((h) => h.id),
                    )
              }
            >
              {t(plural('hooks.board.removeThese', removableLost(owner, lost).length), {
                count: removableLost(owner, lost).length,
              })}
            </Button>
          )}
        </div>
      )}
      {hooks.length > 0 && !owner.problem && !owner.blocked && (!slot || claude) && (
        <Part>
          <RunsChart log={log} run={sumRuns(hooks, log.runs)} why={why} />
          {waits && !owner.conflicts.length && (
            <Button size="sm" variant="primary" className="self-start" onClick={onSync}>
              <RefreshCw size={14} />
              {t('hooks.board.reviewSync')}
            </Button>
          )}
        </Part>
      )}
      {files.map((path) => {
        const own = hooks.filter((h) => h.path === path);
        return (
          <button
            key={path}
            type="button"
            className="flex w-full items-center gap-3 px-4 py-3 text-left [border-top:var(--sep)] hover:bg-sunken"
            onClick={() => onRead(own)}
            {...points(near, own)}
          >
            <AgentTile target={own[0].agent} size="lg" />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <b className="text-[13px] font-semibold">{keyLabel(accounts, own[0].key)}</b>
              <span className="truncate text-xs text-ink-2">{whenAll(t, own)}</span>
            </span>
            <span className="flex shrink-0 items-center gap-0.5 text-xs font-medium text-ink-2">
              {t('hooks.board.view')}
              <ChevronRight size={14} />
            </span>
          </button>
        );
      })}
      <div className="hb-foot flex flex-wrap items-center justify-end gap-x-1 gap-y-2 px-4 py-3 [border-top:var(--sep)]">
        {slot ? (
          <Button size="sm" variant="ghost" onClick={onAll}>
            <ArrowLeft size={14} />
            {t('hooks.board.seeAll', { name: ownerTitle(owner) })}
          </Button>
        ) : (
          <>
            {owner.project && onProject && (
              <Button size="sm" variant="ghost" onClick={() => onProject(owner.project!)}>
                {t('hooks.board.seeProject')}
              </Button>
            )}
            <OwnerButtons owner={owner} on={on} brief />
          </>
        )}
      </div>
    </>
  );
}

/** What is known about a hook on its own page: its week, then each file with the commands in it. */
export function OwnerFacts({
  owner,
  hooks,
  accounts,
  log,
  command,
}: {
  owner: HookOwner;
  hooks: ModelHook[];
  accounts: Record<string, string>;
  log: RunLog;
  command: (text: string) => ReactNode;
}) {
  const t = useT();
  const run = sumRuns(hooks, log.runs);
  return (
    <section className="ss-list hv-facts">
      {(run || !owner.mine) && (
        <div className="hv-fact">
          <b>{t('hooks.board.runs.week')}</b>
          <RunsChart log={log} run={run} />
        </div>
      )}
      {uniq(hooks.map((h) => h.path)).map((path) => {
        const at = hooks.filter((h) => h.path === path);
        const code = at.filter((h) => h.slot === 'code');
        return (
          <div key={path} className="hv-fact">
            <span className="flex min-w-0 items-center gap-2.5">
              <AgentTile target={at[0].agent} size="lg" />
              <span className="min-w-0 flex-1">
                <b>{keyLabel(accounts, at[0].key)}</b>
                <code className="block truncate font-mono text-xs text-ink-3" title={path}>
                  {shortenHome(path)}
                </code>
              </span>
            </span>
            <span className="flex min-w-0 flex-col gap-2">
              {uniq(at.map((h) => h.command).filter(Boolean)).map((c) => (
                <div key={c}>{command(c)}</div>
              ))}
              {code.length > 0 && (
                <span className="hv-names">
                  {code.map((h) => (
                    <code key={h.id}>{h.event}</code>
                  ))}
                </span>
              )}
            </span>
          </div>
        );
      })}
    </section>
  );
}
