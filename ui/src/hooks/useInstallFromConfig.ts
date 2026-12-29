import { useCallback, useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api, isConnectionLost } from '../api/client';
import type { ConfigEntry, InstallFromConfigResult } from '../api/client';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { invalidate } from '../lib/queryEvents';
import { plural, useT } from '../i18n';

export type ConfigInstallPhase = 'idle' | 'running' | 'done' | 'closing';

const COLLAPSE_MS = 450;

/** A skill and an agent may share a name. */
export const configEntryKey = (e: Pick<ConfigEntry, 'kind' | 'name'>) => `${e.kind}/${e.name}`;

/**
 * Installs what config records but the disk lacks, like bare `skillshare install`.
 * While a run is shown, `entries` stays the list it started from so rows can show their results.
 */
export function useInstallFromConfig() {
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

  const live = data?.entries ?? [];
  const entries = phase === 'idle' ? live : snapshot;
  const t = useT();
  const counts = useEntryCounts();
  const done = phase === 'done' || phase === 'closing';
  const repoSkills = useCountUp(result?.installedRepoSkills ?? 0, done);
  const repoAgents = useCountUp(result?.agents.installedRepoAgents ?? 0, done);
  /** Keys of `configEntryKey`. */
  const failed = new Set([
    ...(result?.failed ?? []).map((name) => configEntryKey({ kind: 'skill', name })),
    ...(result?.agents.failed ?? []).map((name) => configEntryKey({ kind: 'agent', name })),
  ]);
  /** Why the run failed, or one line per failed entry. An entry may be missing from `entries`, which lists absent ones only. */
  const reasons = error ?? (result?.failures ?? []).map((f) => `${f.name}: ${f.error}`).join('\n');
  const warnings = (result?.warnings ?? []).join('\n');
  const skillRepos = result?.installedRepos ?? 0;
  const agentRepos = result?.agents.installedRepos ?? 0;
  const skills = (result?.installed ?? 0) - skillRepos;
  const agents = result?.agents.installed ?? 0;
  const moved = result?.moved ?? 0;
  const single = (kind: ConfigEntry['kind']) =>
    entries.filter((e) => !e.tracked && e.kind === kind).length;
  /** What a finished run did: "Installed 1 tracked repo (12 skills), 1 failed". */
  const summary = [
    skillRepos + agentRepos + skills + agents > 0 &&
      t('install.fromConfig.installed', {
        items: counts(skillRepos + agentRepos, skills, agents, [
          skillRepos > 0 &&
            t(plural('install.fromConfig.skills', repoSkills), { count: repoSkills }),
          agentRepos > 0 &&
            t(plural('install.fromConfig.agents', repoAgents), { count: repoAgents }),
        ]),
      }),
    moved > 0 && t('install.fromConfig.moved', { count: moved }),
    failed.size > 0 && t('install.fromConfig.failed', { count: failed.size }),
  ]
    .filter(Boolean)
    .join(', ');
  /** What the entries hold: "1 tracked repo, 2 skills". */
  const contents = counts(
    entries.filter((e) => e.tracked).length,
    single('skill'),
    single('agent'),
  );

  const run = useCallback(async () => {
    setSnapshot(entries); // a retry keeps its rows: what did install is no longer missing
    setPhase('running');
    setError(null);
    try {
      const r = await api.installFromConfig();
      setResult(r);
      setPhase('done');
      void invalidate(queryClient, 'configInstalled');
    } catch (err) {
      if (isConnectionLost(err)) {
        setError(t('common.connectionLost'));
        void invalidate(queryClient, 'configInstalled');
      } else {
        setError((err as Error).message);
      }
      setPhase(done ? 'done' : 'idle'); // idle hides the panel when nothing is missing
    }
  }, [entries, done, queryClient, t]);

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
    reasons,
    warnings,
    summary,
    contents,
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

/** "1 tracked repo, 2 skills, 1 agent": what a list of config entries holds. */
function useEntryCounts() {
  const t = useT();
  return (repos: number, skills: number, agents: number, inRepos: (string | false)[] = []) => {
    const parts: string[] = [];
    if (repos > 0) {
      const label = t(plural('install.fromConfig.repos', repos), { count: repos });
      const held = inRepos.filter(Boolean).join(', ');
      parts.push(held ? `${label} (${held})` : label);
    }
    if (skills > 0) parts.push(t(plural('install.fromConfig.skills', skills), { count: skills }));
    if (agents > 0) parts.push(t(plural('install.fromConfig.agents', agents), { count: agents }));
    return parts.join(', ');
  };
}
