import { useId, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowDownToLine,
  Bot,
  Check,
  CircleCheck,
  CircleMinus,
  CircleX,
  Puzzle,
  RefreshCw,
} from 'lucide-react';
import { api, type CLIProvider, type LocalSkillInfo } from '../api/client';
import { queryKeys } from '../lib/queryKeys';
import { formatSize } from '../lib/format';
import { formatAgentDisplayName } from '../lib/resourceNames';
import { requestFailure, commandFailure, joinNames } from '../lib/cliCommand';
import { useI18n, useT, plural } from '../i18n';
import AgentIcon from './AgentIcon';
import Button from './Button';
import CLIIcon from './CLIIcon';
import CommandBlock from './CommandBlock';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { Checkbox } from './Input';
import SegmentedControl from './SegmentedControl';
import Reveal from './Reveal';
import Spinner from './Spinner';
import Switch from './Switch';
import SyncPreviewModal from './SyncPreviewModal';
import { useSkillsQuery } from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';

type Kind = 'skill' | 'agent';
type Outcome = {
  item: LocalSkillInfo;
  outcome: 'pulled' | 'skipped' | 'failed';
  error?: string;
  reason?: string;
};

function collectSkipReason(reason: string | undefined, t: ReturnType<typeof useT>) {
  const chosen = reason?.match(/^in more than one target; selected the one from (.+)$/);
  if (chosen) return t('collectDialog.skipReason.duplicate', { target: chosen[1] });
  switch (reason) {
    case 'already in source; collect cannot copy it onto itself':
      return t('collectDialog.skipReason.selfCopy');
    case 'source folder holds other skills; rename the skill in the target to collect it':
      return t('collectDialog.skipReason.holdsSkills');
    case 'followed source link preserved; collect cannot replace it':
      return t('collectDialog.skipReason.sourceLink');
    default:
      return reason;
  }
}

const keyOf = (i: LocalSkillInfo) => `${i.targetName}/${i.kind ?? 'skill'}/${i.name}`;
const displayName = (i: LocalSkillInfo) =>
  i.kind === 'agent' ? formatAgentDisplayName(i.name) : i.name;
const KindMark = ({ kind }: { kind?: string }) => (
  <span className={`ss-cat sm ${kind === 'agent' ? 'agent' : 'skill'}`}>
    {kind === 'agent' ? <Bot size={14} /> : <Puzzle size={14} />}
  </span>
);

/** The logo of the CLI that ships the skill, or what kind of item it is. */
const ItemMark = ({ item, cli }: { item: LocalSkillInfo; cli?: CLIProvider }) =>
  cli ? (
    <span className="grid w-[26px] shrink-0 place-items-center">
      <CLIIcon id={cli.id} />
    </span>
  ) : (
    <KindMark kind={item.kind} />
  );

/** Moves skills and agents created inside targets into the source. Without `target` it scans every target. */
export default function CollectDialog({
  target,
  kind,
  onClose,
}: {
  target?: string;
  kind?: Kind;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const queryClient = useQueryClient();
  const ids = useId();
  const [scope, setScope] = useState<Kind | 'both'>(kind ?? 'both');
  const [picked, setPicked] = useState<Set<string> | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [results, setResults] = useState<Outcome[] | null>(null);
  const [syncing, setSyncing] = useState(false);

  const scan = useQuery({
    queryKey: queryKeys.collectScanScope(target, scope),
    queryFn: () => api.collectScan(target, scope === 'both' ? undefined : scope),
    staleTime: 0,
  });
  const source = useSkillsQuery();
  const taken = useMemo(
    () => new Set((source.data?.resources ?? []).map((r) => `${r.kind}/${r.relPath}`)),
    [source.data],
  );
  const conflict = (i: LocalSkillInfo) => taken.has(`${i.kind ?? 'skill'}/${i.name}`);

  const groups = (scan.data?.targets ?? []).filter((g) => g.skills.length > 0);
  const items = groups.flatMap((g) => g.skills);
  // Nothing picked yet: everything except names the source already has.
  const chosen = picked ?? new Set(items.filter((i) => !conflict(i)).map(keyOf));
  const chosenItems = items.filter((i) => chosen.has(keyOf(i)));
  const toggle = (key: string) => {
    const next = new Set(chosen);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    setPicked(next);
  };

  // A skill one of the installed CLIs ships: it can start updating as it is collected.
  const cliData = useQuery({
    queryKey: queryKeys.cliSkills,
    queryFn: () => api.listCliSkills(),
    enabled: kind !== 'agent',
  });
  const cliOf = (i: LocalSkillInfo) =>
    i.kind === 'agent' ? undefined : cliData.data?.providers.find((p) => p.skills.includes(i.name));
  const [keepUpdated, setKeepUpdated] = useState(true);
  const clis = [...new Set(chosenItems.map(cliOf).filter((p) => p !== undefined))];
  const settingUp = keepUpdated && clis.length > 0;
  const commands = clis.flatMap((p) => (p.command ? [p.command] : []));
  const repos = clis.flatMap((p) => (p.repo ? [`github.com/${p.repo}`] : []));

  /** Gives the collected CLI skills their source; one that fails stays collected as it is. */
  const setUp = async (outcomes: Outcome[]) => {
    const { setup } = await api.listCliSkills();
    // A collected skill lands at its name in the source, so its path there is the name. Another
    // folder may hold a skill of the same name that was not collected.
    const pulled = new Set(
      outcomes.filter((o) => o.outcome === 'pulled' && cliOf(o.item)).map((o) => o.item.name),
    );
    const failed = new Map<string, string>();
    const updated = new Set<string>();
    for (const cli of clis) {
      const paths = setup
        .filter((s) => s.provider === cli.id && pulled.has(s.path))
        .map((s) => s.path);
      if (paths.length === 0) continue;
      try {
        const { results } = await api.updateCliSkills(paths, cli.command);
        for (const r of results) {
          if (r.action === 'updated') updated.add(r.name);
          else failed.set(r.name, commandFailure(r, cli.label, t)?.message ?? r.message ?? '');
        }
      } catch (err) {
        const { message } = requestFailure(err, cli.label, t);
        for (const path of paths) failed.set(path, message);
      }
    }
    for (const o of outcomes) {
      const cli = o.outcome === 'pulled' ? cliOf(o.item) : undefined;
      if (!cli) continue;
      const { name } = o.item;
      if (failed.has(name))
        o.reason = t('cliSkills.collect.failed', { cli: cli.label, error: failed.get(name)! });
      else if (updated.has(name)) o.reason = t('cliSkills.collect.updates', { cli: cli.label });
    }
  };

  const noun = kind ?? 'item';
  const run = async () => {
    setBusy(true);
    setError('');
    const outcomes: Outcome[] = [];
    try {
      // Results are keyed by name only. A skill and an agent may share a name.
      const skills = chosenItems.filter((i) => i.kind !== 'agent');
      const agents = chosenItems.filter((i) => i.kind === 'agent');
      for (const [group, force] of [
        [skills.filter((i) => !conflict(i)), false],
        [agents.filter((i) => !conflict(i)), false],
        [skills.filter(conflict), true],
        [agents.filter(conflict), true],
      ] as const) {
        if (!group.length) continue;
        const res = await api.collect({
          skills: group.map((i) => ({ name: i.name, targetName: i.targetName, kind: i.kind })),
          force,
        });
        const reported = new Set<string>();
        for (const item of group) {
          // The API reports by name, so only the first copy sent can have been pulled or failed.
          const first = !reported.has(item.name);
          reported.add(item.name);
          const failure = first ? res.failed?.[item.name] : undefined;
          outcomes.push(
            failure
              ? { item, outcome: 'failed', error: failure }
              : first && res.pulled?.includes(item.name)
                ? { item, outcome: 'pulled' }
                : { item, outcome: 'skipped', reason: res.warnings?.[item.name] },
          );
        }
      }
      if (settingUp) {
        try {
          await setUp(outcomes);
        } catch (err) {
          // They are collected all the same.
          for (const o of outcomes) {
            const cli = o.outcome === 'pulled' ? cliOf(o.item) : undefined;
            if (cli)
              o.reason = t('cliSkills.collect.failed', {
                cli: cli.label,
                error: (err as Error).message,
              });
          }
        }
      }
      setResults(outcomes);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
      void invalidate(queryClient, 'collected', target);
    }
  };

  // Replaces the results dialog rather than stacking a second one on top.
  if (syncing) return <SyncPreviewModal open onClose={onClose} kind={kind} />;

  if (results) {
    const count = (o: Outcome['outcome']) => results.filter((r) => r.outcome === o).length;
    const pulled = count('pulled');
    return (
      <DialogShell
        open
        onClose={onClose}
        padding="none"
        ariaLabel={t('collectDialog.results')}
        className="!max-w-[560px]"
      >
        <DialogHeader
          title={t('collectDialog.results')}
          subtitle={t('collectDialog.resultsSummary', {
            pulled,
            skipped: count('skipped'),
            failed: count('failed'),
          })}
          onClose={onClose}
        />
        <div className="db">
          <div className="ss-list !shadow-none">
            {results.map(({ item, outcome, error: why, reason }) => (
              <div key={keyOf(item)} className="ss-r !min-h-11 !items-start !py-2.5">
                {outcome === 'pulled' ? (
                  <CircleCheck size={16} className="mt-[5px] shrink-0 text-ok" />
                ) : outcome === 'skipped' ? (
                  <CircleMinus size={16} className="mt-[5px] shrink-0 text-ink-3" />
                ) : (
                  <CircleX size={16} className="mt-[5px] shrink-0 text-bad" />
                )}
                <ItemMark item={item} cli={cliOf(item)} />
                <span className="flex min-w-0 flex-1 flex-col gap-0.5 [overflow-wrap:anywhere]">
                  {/* As tall as the kind mark, so the first line centres on it. */}
                  <span className="flex min-h-[26px] flex-wrap items-center gap-x-3">
                    <span className="min-w-0 font-mono text-[13px] font-semibold">
                      {displayName(item)}
                    </span>
                    {!target && (
                      <span className="flex items-center gap-1.5 text-[13px] text-ink-3">
                        <AgentIcon target={item.targetName} size={14} />
                        {item.targetName}
                      </span>
                    )}
                  </span>
                  <span
                    className={`text-[13px] ${outcome === 'failed' ? 'text-bad' : 'text-ink-2'}`}
                  >
                    {outcome === 'pulled'
                      ? [t('collectDialog.pulled'), reason].filter(Boolean).join(' · ')
                      : outcome === 'skipped'
                        ? (collectSkipReason(reason, t) ?? t('collectDialog.skipped'))
                        : t('collectDialog.failed', { error: why ?? '' })}
                  </span>
                </span>
              </div>
            ))}
          </div>
          {pulled > 0 && <p className="text-[13px] text-ink-2">{t('collectDialog.pulledHint')}</p>}
        </div>
        <div className="df">
          <Button variant="ghost" onClick={onClose}>
            {t('common.close')}
          </Button>
          {pulled > 0 && (
            <Button variant="primary" onClick={() => setSyncing(true)}>
              <RefreshCw size={15} />
              {t('syncPreview.syncNowButton')}
            </Button>
          )}
        </div>
      </DialogShell>
    );
  }

  const title = target
    ? t('collectDialog.titleFrom', { name: target })
    : t('collectDialog.titleAll');
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={busy}
      ariaLabel={title}
      className="!max-w-[700px]"
    >
      <DialogHeader
        title={title}
        subtitle={t(`collectDialog.subtitle.${kind ?? 'all'}`)}
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db">
        {!kind && (
          <div className="flex items-center gap-2.5">
            <span className="text-[13px] text-ink-2">{t('collectDialog.lookFor')}</span>
            <SegmentedControl
              value={scope}
              onChange={(v) => {
                setScope(v);
                setPicked(null);
              }}
              options={[
                { value: 'skill', label: 'Skills' },
                { value: 'agent', label: 'Agents' },
                { value: 'both', label: t('collectDialog.both') },
              ]}
            />
            <span className="flex-1" />
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void scan.refetch()}
              loading={scan.isFetching}
              disabled={busy}
            >
              {!scan.isFetching && <RefreshCw size={14} />}
              {t('collectDialog.scanAgain')}
            </Button>
          </div>
        )}
        {scan.data?.failed?.map((f) => (
          <div key={`${f.targetName}/${f.error}`} className="ss-note bad">
            <span className="min-w-0 flex-1 break-words">
              {f.targetName}: {f.error}
            </span>
          </div>
        ))}
        {scan.isPending ? (
          <div className="flex items-center gap-2 text-[13px] text-ink-2">
            <Spinner size="sm" />
            {t('collectDialog.scanning')}
          </div>
        ) : scan.error ? (
          <div className="ss-note bad">
            <span className="flex-1">{scan.error.message}</span>
          </div>
        ) : items.length === 0 ? (
          !scan.data.failed && (
            <div className="ss-note inf">
              <span className="flex-1">
                {t(target ? 'collectDialog.emptyTarget' : 'collectDialog.emptyAll')}
              </span>
            </div>
          )
        ) : (
          <div className="ss-list max-h-[360px] overflow-y-auto !shadow-none">
            <div className="ss-lh !px-4">
              <Checkbox
                label={t(plural('collectDialog.found', items.length), { count: items.length })}
                checked={chosenItems.length === items.length}
                indeterminate={chosenItems.length > 0 && chosenItems.length < items.length}
                onChange={(on) => setPicked(new Set(on ? items.map(keyOf) : []))}
                disabled={busy}
              />
              <span className="flex-1" />
              <span>
                {t('collectDialog.selected', { selected: chosenItems.length, total: items.length })}
              </span>
            </div>
            {groups.map((g) => (
              <div key={g.targetName} className="contents">
                {!target && (
                  <div className="ss-gh">
                    <AgentIcon target={g.targetName} size={18} />
                    <span className="font-semibold">{g.targetName}</span>
                    <span className="text-ink-3">
                      {t('collectDialog.groupCount', { count: g.skills.length })}
                    </span>
                  </div>
                )}
                {g.skills.map((item) => {
                  const key = keyOf(item);
                  const on = chosen.has(key);
                  const clash = conflict(item);
                  const cli = cliOf(item);
                  return (
                    <div key={key} className={`ss-r !min-h-11 ${on ? 'sel' : ''}`}>
                      <Checkbox
                        label={displayName(item)}
                        hideLabel
                        checked={on}
                        onChange={() => toggle(key)}
                        disabled={busy}
                      />
                      <ItemMark item={item} cli={cli} />
                      <span
                        className="w-[180px] shrink-0 truncate font-mono text-[13px] font-semibold"
                        title={displayName(item)}
                      >
                        {displayName(item)}
                      </span>
                      <span
                        className={`min-w-0 flex-1 truncate text-[13px] ${clash && on ? 'text-warn' : 'text-ink-2'}`}
                      >
                        {clash
                          ? t(on ? 'collectDialog.replaces' : 'collectDialog.exists')
                          : cli
                            ? t('cliSkills.comesWith', { cli: cli.label })
                            : formatSize(item.size)}
                      </span>
                    </div>
                  );
                })}
              </div>
            ))}
          </div>
        )}
        {clis.length > 0 && (
          <>
            <div className="flex items-start gap-3.5">
              <div className="flex flex-1 flex-col gap-0.5">
                <span id={`${ids}keep`} className="font-semibold">
                  {t('cliSkills.collect.switch', {
                    names: joinNames(
                      clis.map((p) => p.label),
                      locale,
                    ),
                  })}
                </span>
                <span className="text-[13px] text-ink-2">{t('cliSkills.collect.switchHint')}</span>
              </div>
              <Switch
                checked={keepUpdated}
                onChange={setKeepUpdated}
                aria-labelledby={`${ids}keep`}
                className="mt-0.5 shrink-0"
                disabled={busy}
              />
            </div>
            <Reveal open={settingUp} still>
              <div className="flex flex-col gap-4">
                {commands.length > 0 && (
                  <CommandBlock label={t('cliSkills.collect.runs')} commands={commands} />
                )}
                {repos.length > 0 && (
                  <CommandBlock label={t('cliSkills.accept.downloads')} commands={repos} />
                )}
              </div>
            </Reveal>
          </>
        )}
        {error && (
          <div className="ss-note bad">
            <span className="flex-1">{error}</span>
          </div>
        )}
        {items.length > 0 && (
          <p className="text-[13px] leading-relaxed text-ink-2">{t('collectDialog.hint')}</p>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button variant="primary" onClick={run} loading={busy} disabled={chosenItems.length === 0}>
          {!busy && (settingUp ? <Check size={15} /> : <ArrowDownToLine size={15} />)}
          {settingUp
            ? t(plural('cliSkills.collect.run', chosenItems.length), { count: chosenItems.length })
            : t(plural(`collectDialog.run.${noun}`, chosenItems.length), {
                count: chosenItems.length,
              })}
        </Button>
      </div>
    </DialogShell>
  );
}
