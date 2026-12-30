import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowDownToLine,
  Bot,
  CircleCheck,
  CircleMinus,
  CircleX,
  Puzzle,
  RefreshCw,
} from 'lucide-react';
import { api, type LocalSkillInfo } from '../api/client';
import { queryKeys } from '../lib/queryKeys';
import { formatSize } from '../lib/format';
import { formatAgentDisplayName } from '../lib/resourceNames';
import { useT, plural } from '../i18n';
import AgentIcon from './AgentIcon';
import Button from './Button';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { Checkbox } from './Input';
import SegmentedControl from './SegmentedControl';
import Spinner from './Spinner';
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
  const queryClient = useQueryClient();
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
                <KindMark kind={item.kind} />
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
                      ? t('collectDialog.pulled')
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
      className="!max-w-[620px]"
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
                  return (
                    <div key={key} className={`ss-r !min-h-11 ${on ? 'sel' : ''}`}>
                      <Checkbox
                        label={displayName(item)}
                        hideLabel
                        checked={on}
                        onChange={() => toggle(key)}
                        disabled={busy}
                      />
                      <KindMark kind={item.kind} />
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
                          : formatSize(item.size)}
                      </span>
                    </div>
                  );
                })}
              </div>
            ))}
          </div>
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
          {!busy && <ArrowDownToLine size={15} />}
          {t(plural(`collectDialog.run.${noun}`, chosenItems.length), {
            count: chosenItems.length,
          })}
        </Button>
      </div>
    </DialogShell>
  );
}
