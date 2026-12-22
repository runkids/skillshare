import { useState, type CSSProperties } from 'react';
import { ArrowRightLeft, Check, CircleAlert, CircleArrowUp, Package, X } from 'lucide-react';
import { manageableTargets, targetMap } from '../../api/plugins';
import type { PluginInventory, PluginPlan, PluginTarget } from '../../api/plugins';
import AgentTile from '../AgentTile';
import BusyStatus from '../BusyStatus';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import DialogShell from '../DialogShell';
import DrawnCheck from '../DrawnCheck';
import IconButton from '../IconButton';
import ProgressBar from '../ProgressBar';
import { plural, useT } from '../../i18n';
import { shortenPath } from '../../lib/paths';
import { keyedMessage } from './outcomeText';
import { PluginTile, Toggle, VersionChange } from './PluginList';
import {
  herdrPackageTest,
  installedVersion,
  needsAttention,
  unverified as isUnverified,
  updatedTargets,
  versionMoves,
  type BatchItem,
  type UpdatePick,
} from './pluginsFlow';
import T3Details from './T3Details';
import { UnchangedRuns } from './PluginRuns';

interface Props {
  open: boolean;
  /** What the last check found. */
  plan: PluginPlan | null;
  /** What of it is still to update, after the updates applied since. */
  pending: UpdatePick[];
  inventory: PluginInventory;
  /** The batch under way or just finished; none while picking. */
  batch: BatchItem[] | null;
  busy: boolean;
  isPi: (name: string) => boolean;
  onUpdate: (picks: UpdatePick[]) => void;
  /** Switch an import to the plugin's source, which its Agent's marketplace left unchecked. */
  onManage: (name: string, target: PluginTarget) => void;
  onStop: () => void;
  onClose: () => void;
}

/** What a check found, one row per plugin: tick what to update, watch it run, retry what failed. */
export default function PluginUpdateDialog({
  open,
  plan,
  pending,
  inventory,
  batch,
  busy,
  isPi,
  onUpdate,
  onManage,
  onStop,
  onClose,
}: Props) {
  const t = useT();
  const changes = plan?.changes ?? [];
  const pluginTargets = targetMap(inventory.targetDefinitions);
  const label = (target: string) => pluginTargets[target]?.label ?? target;
  // Only what is still behind and can be updated from here gets a tick; an update applied since the check took its Agent off.
  const found = changes.filter(
    (c) =>
      c.action === 'update-available' &&
      pending.some((p) => p.name === c.name && p.targets.includes(c.target)),
  );
  const names = pending.map((p) => p.name);
  const unverified = changes.filter(isUnverified);
  // A source that no longer offers a compatible plugin for an Agent: nothing can be updated there
  // until that changes.
  const blocked = changes.filter((c) => c.action === 'blocked');
  const others = [
    {
      title: t('plugins.updateDialog.blockedTitle'),
      rows: blocked,
      tag: <span className="ss-tag bad">{t('plugins.blocked')}</span>,
    },
    // A T3 frontend is only tracked, so nothing blocks it; its details and message say what is left.
    { title: t('plugins.hostBlocked'), rows: changes.filter(needsAttention), tag: null },
    {
      title: t('plugins.updateDialog.unverifiedTitle'),
      rows: unverified,
      tag: <span className="ss-tag warn">{t('plugins.unverified')}</span>,
    },
  ].filter((g) => g.rows.length > 0);
  const idle = changes
    .filter((c) => c.action === 'noop' && !c.guidance && !needsAttention(c))
    .map((c) => ({
      name: c.name,
      target: c.target,
      frontend: c.frontend,
      version: installedVersion(inventory, c.name, c.target) ?? c.binding?.version,
    }));
  return (
    <DialogShell
      open={open}
      onClose={onClose}
      preventClose={busy}
      ariaLabel={t('plugins.updateDialog.title')}
      maxWidth="2xl"
      padding="none"
    >
      {batch ? (
        <Running
          batch={batch}
          busy={busy}
          inventory={inventory}
          isPi={isPi}
          label={label}
          onRetry={(item) => onUpdate([{ name: item.name, targets: item.failed ?? item.targets }])}
          onStop={onStop}
          onClose={onClose}
        />
      ) : (
        <Picking
          key={plan?.revision}
          names={names}
          attention={others.length > 0}
          current={others.length === 0 ? new Set(idle.map((r) => r.name)).size : 0}
          inventory={inventory}
          label={label}
          busy={busy}
          onUpdate={onUpdate}
          onClose={onClose}
          found={found.map((c) => ({
            name: c.name,
            target: c.target,
            version: c.binding?.version,
            commit: c.binding?.commit,
            frontend: c.frontend,
            note: keyedMessage(t, c),
          }))}
        >
          {others.map((g) => (
            <div key={g.title} className="flex flex-col gap-2">
              <span className="text-xs font-medium text-ink-3">
                {g.title} · {g.rows.length}
              </span>
              <div className="ss-list">
                {g.rows.map((c) => {
                  // An import its Agent's marketplace keeps can come from the plugin's source instead.
                  const source =
                    c.messageKey === 'plugins.note.nativeCheck' &&
                    manageableTargets(inventory, c.name).includes(c.target)
                      ? inventory.packages[c.name]?.source
                      : undefined;
                  return (
                    <div key={`${c.name}:${c.target}`} className="ss-r flex-wrap">
                      <AgentTile target={c.target} />
                      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <span className="flex flex-wrap items-center gap-x-2">
                          <span className="font-mono font-semibold">{c.name}</span>
                          <span className="text-[13px] text-ink-2">{label(c.target)}</span>
                          <VersionChange from={installedVersion(inventory, c.name, c.target)} />
                        </span>
                        {source ? (
                          <span className="text-xs text-ink-3">
                            {t('plugins.manageHint', {
                              agent: label(c.target),
                              source: shortenPath(source),
                            })}
                          </span>
                        ) : (
                          (c.action !== 'noop' || c.guidance) && (
                            <span className="text-xs text-ink-3">{keyedMessage(t, c)}</span>
                          )
                        )}
                      </span>
                      {source ? (
                        <Button
                          variant="secondary"
                          size="sm"
                          className="shrink-0"
                          disabled={busy}
                          onClick={() => onManage(c.name, c.target)}
                        >
                          <ArrowRightLeft size={14} />
                          {t('plugins.manage')}
                        </Button>
                      ) : (
                        g.tag
                      )}
                      {c.frontend && (
                        <span className="basis-full">
                          <T3Details frontend={c.frontend} />
                        </span>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>
          ))}
          {/* With nothing to update or look into, what is up to date is the whole answer, so it shows open. */}
          <UnchangedRuns
            runs={idle}
            isPi={isPi}
            versions
            expanded={names.length === 0 && others.length === 0 ? { label } : undefined}
          />
        </Picking>
      )}
    </DialogShell>
  );
}

type Found = {
  frontend?: PluginPlan['changes'][number]['frontend'];
  name: string;
  target: PluginTarget;
  version?: string;
  commit?: string;
  note: string;
};

/** The dialog's header as on the Skills update page: a tile for the state, then what is happening. */
function Hero({
  icon,
  tone = '',
  title,
  sub,
  busy,
  onClose,
}: {
  icon: React.ReactNode;
  tone?: string;
  title: React.ReactNode;
  sub: string;
  busy: boolean;
  onClose: () => void;
}) {
  const t = useT();
  return (
    <div className="dh items-center" aria-live="polite">
      <div className="flex min-w-0 items-center gap-3.5">
        <span className={`ss-update-icon ${tone}`}>{icon}</span>
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 className="ss-h2">{title}</h2>
          <p className="text-[13px] text-ink-2">{sub}</p>
        </div>
      </div>
      <IconButton
        icon={<X size={16} />}
        label={t('common.close')}
        disabled={busy}
        onClick={onClose}
      />
    </div>
  );
}

function Picking({
  names,
  attention,
  current,
  found,
  inventory,
  label,
  busy,
  onUpdate,
  onClose,
  children,
}: {
  names: string[];
  attention: boolean;
  /** How many plugins are up to date, when that is all the check found. */
  current: number;
  found: Found[];
  inventory: PluginInventory;
  label: (target: string) => string;
  busy: boolean;
  onUpdate: (picks: UpdatePick[]) => void;
  onClose: () => void;
  children: React.ReactNode;
}) {
  const t = useT();
  const targetsOf = (name: string) => found.filter((c) => c.name === name).map((c) => c.target);
  // Everything starts ticked; a plugin on several Agents can have one left out.
  const [picked, setPicked] = useState<Record<string, PluginTarget[]>>(() =>
    Object.fromEntries(names.map((name) => [name, targetsOf(name)])),
  );
  const pickedOf = (name: string) => picked[name] ?? [];
  const picks: UpdatePick[] = names
    .map((name) => ({ name, targets: pickedOf(name) }))
    .filter((p) => p.targets.length > 0);
  const all = picks.length === names.length;
  const agents = picks.reduce((n, p) => n + p.targets.length, 0);
  const setAll = (on: boolean) =>
    setPicked(Object.fromEntries(names.map((name) => [name, on ? targetsOf(name) : []])));
  const toggle = (name: string, target: PluginTarget, on: boolean) =>
    setPicked((prev) => ({
      ...prev,
      [name]: on ? [...(prev[name] ?? []), target] : (prev[name] ?? []).filter((x) => x !== target),
    }));
  return (
    <>
      {names.length > 0 ? (
        <Hero
          icon={<CircleArrowUp size={20} />}
          title={t(plural('plugins.updateDialog.available', names.length), { count: names.length })}
          sub={t('plugins.updateDialog.pickHelp')}
          busy={busy}
          onClose={onClose}
        />
      ) : attention ? (
        <Hero
          icon={<CircleArrowUp size={20} />}
          title={t('plugins.updateDialog.title')}
          sub={t('plugins.updateDialog.noneHere')}
          busy={busy}
          onClose={onClose}
        />
      ) : (
        <Hero
          icon={<Check size={20} strokeWidth={2.6} className="ss-pop" />}
          tone="ok"
          title={
            current > 0
              ? t(plural('plugins.updateDialog.allCurrent', current), { count: current })
              : t('plugins.updateDialog.none')
          }
          sub={t('plugins.updateDialog.justChecked')}
          busy={busy}
          onClose={onClose}
        />
      )}
      <div className="db flex flex-col gap-4 overflow-y-auto">
        {names.length > 0 && (
          <div className="ss-list">
            <div className="ss-gh gap-3">
              <Checkbox
                size="sm"
                label={t('plugins.updateDialog.selectAll')}
                checked={all}
                indeterminate={!all && picks.length > 0}
                onChange={setAll}
              />
              <span className="text-xs text-ink-3">
                {t('plugins.updateDialog.selected', { count: picks.length, total: names.length })} ·{' '}
                {t(plural('plugins.updateDialog.agents', agents), { count: agents })}
              </span>
            </div>
            {names.map((name) => {
              const rows = found.filter((c) => c.name === name);
              const on = pickedOf(name).length > 0;
              const { moves, shared } = versionMoves(inventory, name, rows);
              const note = rows.find((c) => c.note)?.note;
              return (
                <div key={name} className="ss-r flex-wrap items-start py-3">
                  <Checkbox
                    size="sm"
                    hideLabel
                    label={name}
                    checked={on}
                    onChange={(checked) =>
                      setPicked((prev) => ({ ...prev, [name]: checked ? targetsOf(name) : [] }))
                    }
                    className="mt-2"
                  />
                  <AgentTile
                    target={rows.length === 1 ? rows[0].target : undefined}
                    fallback={<Package size={15} />}
                    className="mt-0.5"
                  />
                  <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                    {/* As tall as the icon with its margin, so the first line centers on it. */}
                    <span className="flex min-h-[34px] flex-wrap items-center gap-x-2">
                      <span className="font-mono font-semibold">{name}</span>
                      {rows.length === 1 && (
                        <span className="text-[13px] text-ink-2">{label(rows[0].target)}</span>
                      )}
                      {shared && <VersionChange {...moves[0]} />}
                      {rows.length > 1 && (
                        <span className="text-xs text-ink-3">
                          {t(plural('plugins.updateDialog.agents', rows.length), {
                            count: rows.length,
                          })}
                        </span>
                      )}
                    </span>
                    {rows.length > 1 && (
                      <span className="flex flex-wrap items-center gap-1.5">
                        {rows.map((c) => (
                          <Toggle
                            key={c.target}
                            target={c.target}
                            label={label(c.target)}
                            on={pickedOf(name).includes(c.target)}
                            applying={false}
                            disabled={busy}
                            onClick={() =>
                              toggle(name, c.target, !pickedOf(name).includes(c.target))
                            }
                          />
                        ))}
                      </span>
                    )}
                    {!shared &&
                      moves.map((m) => (
                        <span key={m.target} className="flex items-center gap-2 text-xs text-ink-3">
                          {label(m.target)}
                          <VersionChange {...m} />
                        </span>
                      ))}
                    {note && <span className="text-xs text-ink-3">{note}</span>}
                  </span>
                  {rows.map(
                    (c) =>
                      c.frontend && (
                        <span key={c.target} className="basis-full">
                          <T3Details frontend={c.frontend} />
                        </span>
                      ),
                  )}
                </div>
              );
            })}
          </div>
        )}
        {children}
      </div>
      <div className="df">
        {names.length > 0 ? (
          <>
            <Button variant="ghost" disabled={busy} onClick={onClose}>
              {t('common.cancel')}
            </Button>
            <Button disabled={busy || picks.length === 0} onClick={() => onUpdate(picks)}>
              {t(plural('plugins.updateDialog.updateSelected', picks.length), {
                count: picks.length,
              })}
            </Button>
          </>
        ) : (
          <Button onClick={onClose}>{t('plugins.updateDialog.finish')}</Button>
        )}
      </div>
    </>
  );
}

/**
 * The Agents a plugin updates on, as the check progress shows them: grey while waiting, turning
 * under an arc while being updated, in colour once updated, one after another.
 */
function AgentProgress({ item, label }: { item: BatchItem; label: (target: string) => string }) {
  const updated = updatedTargets(item);
  return (
    <span className="ss-ask">
      {item.targets.map((target, i) => (
        <span
          key={target}
          title={label(target)}
          data-asking={item.status === 'running' ? '' : undefined}
          data-idle={item.status !== 'running' && !updated.includes(target) ? '' : undefined}
          style={{ '--d': `${i * 60}ms` } as CSSProperties}
        >
          <AgentTile target={target} size="sm" />
        </span>
      ))}
      <span className="sr-only">{item.targets.map(label).join(', ')}</span>
    </span>
  );
}

function Running({
  batch,
  busy,
  inventory,
  isPi,
  label,
  onRetry,
  onStop,
  onClose,
}: {
  batch: BatchItem[];
  busy: boolean;
  inventory: PluginInventory;
  isPi: (name: string) => boolean;
  label: (target: string) => string;
  onRetry: (item: BatchItem) => void;
  onStop: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const isHerdr = herdrPackageTest(inventory);
  // A plugin counts as updated when any of its Agents was; one where another Agent was skipped says so on its row.
  const done = batch.filter((i) => i.status !== 'failed' && updatedTargets(i).length > 0).length;
  const failed = batch.filter((i) => i.status === 'failed').length;
  const settled = batch.filter((i) => i.status !== 'waiting' && i.status !== 'running').length;
  const current = batch.find((i) => i.status === 'running');
  const status = (item: BatchItem) => {
    if (item.status === 'running')
      return <BusyStatus>{t('plugins.updateDialog.updating')}</BusyStatus>;
    if (item.status === 'waiting')
      return <span className="text-[13px] text-ink-3">{t('plugins.updateDialog.waiting')}</span>;
    if (item.status === 'done')
      return (
        <span className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-ok">
          <Check size={15} strokeWidth={2.6} className="ss-pop" />
          {t('plugins.updateDialog.done')}
        </span>
      );
    if (item.status === 'skipped')
      return <span className="ss-st warn">{t('plugins.outcome.skipped')}</span>;
    return <span className="ss-st bad">{t('plugins.outcome.failed')}</span>;
  };
  return (
    <>
      {busy ? (
        <Hero
          icon={<CircleArrowUp size={20} />}
          busy={busy}
          onClose={onClose}
          sub={t('plugins.updateDialog.runningHelp')}
          title={
            <>
              {t('plugins.updateDialog.running', {
                done: Math.min(settled + 1, batch.length),
                total: batch.length,
              })}
              {current && (
                <span className="ml-3 font-mono text-[14px] font-medium text-ink-2">
                  {current.name}
                </span>
              )}
            </>
          }
        />
      ) : failed > 0 ? (
        <Hero
          icon={<CircleAlert size={20} />}
          tone="warn"
          busy={busy}
          onClose={onClose}
          title={t('plugins.updateDialog.doneFailed', { updated: done, failed })}
          sub={t('plugins.updateDialog.doneHelp')}
        />
      ) : (
        <Hero
          icon={<DrawnCheck />}
          tone="ok after"
          busy={busy}
          onClose={onClose}
          title={t(plural('plugins.updateDialog.updated', done), { count: done })}
          sub={t('plugins.updateDialog.doneHelp')}
        />
      )}
      <div className="db flex flex-col gap-4 overflow-y-auto">
        <ProgressBar
          active={busy}
          value={settled}
          max={batch.length}
          label={t('plugins.updateDialog.title')}
          className={`lead keep [--bar-gap:16px] ${!busy && done === batch.length ? 'ok' : ''}`}
        />
        <div className="ss-list">
          {batch.map((item) => {
            // A row no check showed keeps the version it has.
            const { moves, shared } = item.versions ?? {
              moves: [
                {
                  target: item.targets[0],
                  from: installedVersion(inventory, item.name, item.targets[0]),
                },
              ],
              shared: true,
            };
            return (
              <div
                key={item.name}
                className={`ss-r flex-wrap items-start ${{ failed: 'bg-bad-bg', running: 'updating', waiting: 'dim', done: 'flash', skipped: '' }[item.status]}`}
              >
                <span className="mt-0.5 inline-flex">
                  <PluginTile
                    inventory={inventory}
                    name={item.name}
                    kind={isPi(item.name) ? 'pi' : isHerdr(item.name) ? 'herdr' : undefined}
                  />
                </span>
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="nm truncate font-mono" title={item.name}>
                    {item.name}
                  </span>
                  <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <AgentProgress item={item} label={label} />
                    {shared && <VersionChange {...moves[0]} />}
                  </span>
                  {!shared &&
                    moves.map((m) => (
                      <span
                        key={m.target}
                        className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-ink-3"
                      >
                        {label(m.target)}
                        <VersionChange {...m} />
                      </span>
                    ))}
                  {item.failed && updatedTargets(item).length > 0 && (
                    <span className="text-xs text-ink-3">
                      {t(
                        item.status === 'failed'
                          ? 'plugins.updateDialog.partFailed'
                          : 'plugins.updateDialog.partSkipped',
                        {
                          done: updatedTargets(item).map(label).join(' · '),
                          failed: item.failed.map(label).join(' · '),
                        },
                      )}
                    </span>
                  )}
                  {item.note && (
                    <span
                      className={
                        item.status === 'failed'
                          ? 'font-mono text-xs text-bad'
                          : 'text-xs text-ink-3'
                      }
                    >
                      {item.note}
                    </span>
                  )}
                </span>
                <span className="shrink-0 self-center whitespace-nowrap">{status(item)}</span>
                {(item.status === 'failed' || item.status === 'skipped') &&
                  !item.stale &&
                  !busy && (
                    <Button
                      size="sm"
                      variant="secondary"
                      className="self-center"
                      onClick={() => onRetry(item)}
                    >
                      {t('plugins.updateDialog.retry')}
                    </Button>
                  )}
                {item.frontend && (
                  <span className="basis-full">
                    <T3Details frontend={item.frontend} />
                  </span>
                )}
              </div>
            );
          })}
        </div>
        {!busy && batch.some((item) => item.targets.some((target) => target !== 't3')) && (
          <p className="text-xs text-ink-3">{t('plugins.nativeHelp')}</p>
        )}
      </div>
      <div className="df">
        {/* The server clears an earlier stop as the batch starts, so Stop waits until a plugin is under way. */}
        {busy ? (
          <>
            <span className="mr-auto text-xs text-ink-3">{t('plugins.updateDialog.stopHelp')}</span>
            <Button variant="secondary" onClick={onStop} disabled={!current}>
              {t('plugins.updateDialog.stop')}
            </Button>
          </>
        ) : (
          <Button onClick={onClose}>{t('plugins.updateDialog.finish')}</Button>
        )}
      </div>
    </>
  );
}
