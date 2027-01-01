import { useCallback, useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api, isConnectionLost } from '../api/client';
import type { ConfigEntry, InstallFromConfigResult } from '../api/client';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { stoppedItemMessage } from '../lib/batchStop';
import { invalidate } from '../lib/queryEvents';
import { plural, useT } from '../i18n';

export type ConfigInstallPhase = 'idle' | 'running' | 'done' | 'closing';

const COLLAPSE_MS = 450;

/**
 * Installs what config records but the disk lacks, like bare `skillshare install`, for one kind.
 * While a run is shown, `entries` stays the list it started from so rows can show their results.
 */
export function useInstallFromConfig(kind: ConfigEntry['kind']) {
  const queryClient = useQueryClient();
  const { data } = useQuery({
    queryKey: queryKeys.missingConfigEntries,
    queryFn: () => api.missingConfigEntries(),
    staleTime: staleTimes.missingConfigEntries,
  });
  const [phase, setPhase] = useState<ConfigInstallPhase>('idle');
  const [snapshot, setSnapshot] = useState<ConfigEntry[]>([]);
  const [result, setResult] = useState<InstallFromConfigResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const live = (data?.entries ?? []).filter((e) => e.kind === kind);
  const entries = phase === 'idle' ? live : snapshot;
  const t = useT();
  const counts = useEntryCounts(kind);
  const done = phase === 'done' || phase === 'closing';
  const repoSkills = useCountUp(result?.installedRepoSkills ?? 0, done);
  /** Skills left out because the user did not agree to run their CLI's command. */
  const skipped = new Set(
    (result?.failures ?? []).filter((f) => f.code === 'command.not_approved').map((f) => f.name),
  );
  const failed = new Set((result?.failed ?? []).filter((name) => !skipped.has(name)));
  /** Why the run failed, or one line per failed entry. An entry may be missing from `entries`, which lists absent ones only. */
  const reasons =
    error ??
    (result?.failures ?? [])
      .filter((f) => !skipped.has(f.name))
      .map((f) => `${f.name}: ${f.error}`)
      .join('\n');
  const warnings = (result?.warnings ?? []).join('\n');
  const restored = result?.restoredRepos ?? 0;
  const installedRepos = (result?.installedRepos ?? 0) - restored;
  const installed = (result?.installed ?? 0) - restored;
  const moved = result?.moved ?? 0;
  const repos = entries.filter((e) => e.tracked).length;
  /** What a finished run did: "Installed 1 tracked repo (12 skills), 1 failed". */
  const summary = [
    installed > 0 &&
      t('install.fromConfig.installed', {
        items: counts(
          installedRepos,
          installed - installedRepos,
          installedRepos > 0 && !restored ? repoSkills : undefined,
        ),
      }),
    restored > 0 && t('install.fromConfig.restored', { items: counts(restored, 0) }),
    moved > 0 && t('install.fromConfig.moved', { count: moved }),
    failed.size > 0 && t('install.fromConfig.failed', { count: failed.size }),
    skipped.size > 0 && t('update.summary.skipped', { count: skipped.size }),
  ]
    .filter(Boolean)
    .join(', ');
  /** What the entries hold: "1 tracked repo, 2 skills". */
  const contents = counts(repos, entries.length - repos);

  /** The commands a run needs approved first. */
  const commands = [...new Set(entries.flatMap((e) => (e.command ? [e.command] : [])))];

  const run = useCallback(
    async (approve?: string[]) => {
      setSnapshot(entries); // a retry keeps its rows: what did install is no longer missing
      setPhase('running');
      setError(null);
      try {
        const r = await (approve
          ? api.installFromConfig(kind, approve)
          : api.installFromConfig(kind));
        if (r.restoredRepos) {
          setSnapshot((rows) =>
            rows.map((row) =>
              row.missingGit && !r.failed.includes(row.name) ? { ...row, missingGit: false } : row,
            ),
          );
        }
        setResult(r);
        setPhase('done');
        void invalidate(queryClient, 'configInstalled');
      } catch (err) {
        if (isConnectionLost(err)) {
          setError(t('common.connectionLost'));
          void invalidate(queryClient, 'configInstalled');
        } else {
          setError(stoppedItemMessage((err as Error).message, t) ?? null);
        }
        setPhase(done ? 'done' : 'idle'); // idle hides the panel when nothing is missing
      }
    },
    [kind, entries, done, queryClient, t],
  );

  /** Collapses the finished panel, then hands the list back to the query. */
  const dismiss = useCallback(() => {
    setPhase('closing');
    timer.current = setTimeout(() => {
      setPhase('idle');
      setResult(null);
    }, COLLAPSE_MS);
  }, []);

  return {
    entries,
    file: data?.file ?? '.metadata.json',
    phase,
    done,
    failed,
    skipped,
    reasons,
    warnings,
    summary,
    contents,
    commands,
    restoredOnly: restored > 0 && installed === 0 && moved === 0,
    error,
    run,
    dismiss,
  };
}

/** Counts up from 0 to `target` once `active` turns on, for a summary number that fills in. */
function useCountUp(target: number, active: boolean) {
  const [value, setValue] = useState(0);
  useEffect(() => {
    if (!active) {
      setValue(0);
      return;
    }
    if (target <= 0 || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
      setValue(target);
      return;
    }
    const step = Math.max(1, Math.ceil(target / 24));
    const id = setInterval(
      () =>
        setValue((v) => {
          const next = Math.min(target, v + step);
          if (next === target) clearInterval(id);
          return next;
        }),
      40,
    );
    return () => clearInterval(id);
  }, [target, active]);
  return value;
}

/** "1 tracked repo, 2 skills": what a list of config entries of one kind holds. */
function useEntryCounts(kind: ConfigEntry['kind']) {
  const t = useT();
  const items = (n: number) => t(plural(`install.fromConfig.${kind}s`, n), { count: n });
  return (repos: number, single: number, inRepos?: number) => {
    const parts: string[] = [];
    if (repos > 0) {
      const label = t(plural('install.fromConfig.repos', repos), { count: repos });
      parts.push(inRepos === undefined ? label : `${label} (${items(inRepos)})`);
    }
    if (single > 0) parts.push(items(single));
    return parts.join(', ');
  };
}
