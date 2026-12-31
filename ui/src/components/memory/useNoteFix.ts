import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { useToast } from '../Toast';
import { findingKey, memoryErrorMessage } from './memoryView';
import {
  archivedLinkFixes,
  brokenLinkFixes,
  duplicateFixes,
  linkTargets,
  listAllFix,
} from './noteFixes';
import type { NoteChange, NoteFix } from './noteFixes';
import { useLogWarning } from './useLogWarning';

const NEXT_REVIEWS = [30, 90, 180, 365];

const dayAfter = (days: number) => {
  const day = new Date();
  day.setDate(day.getDate() + days);
  return day.toLocaleDateString('sv-SE');
};

/** Reads the notes again before a fix is offered, so it starts from what is on disk. */
async function readFixes(finding: MemoryFinding, notes: MemoryNote[]): Promise<NoteFix[]> {
  switch (finding.code) {
    case 'review_due': {
      const { review } = finding;
      if (!review) return [];
      const { path, version, content: before = '' } = await api.readMemoryNote(finding.path);
      if (version !== review.version)
        throw new ApiError(409, 'changed', { code: 'memory_conflict' });
      const plan = async (id: string, request: { confirm: true } | { until: string }) => {
        const { content: after } = await api.planMemoryReview(before, request);
        const date = 'until' in request ? request.until : undefined;
        return { id, date, changes: [{ path, version, before, after }] };
      };
      // Without an interval of its own, nobody but the reader can say when to look again.
      return review.days
        ? [await plan('verify', { confirm: true })]
        : Promise.all(NEXT_REVIEWS.map((days) => plan(`${days}`, { until: dayAfter(days) })));
    }
    case 'broken_link':
      return brokenLinkFixes(
        await api.readMemoryNote(finding.path),
        finding.target ?? '',
        linkTargets(notes),
      );
    case 'archived_link':
      return archivedLinkFixes(await api.readMemoryNote(finding.path), finding.target ?? '');
    case 'unindexed': {
      const index = await api.readMemoryNote(finding.target ?? '');
      if (finding.paths.length > 1)
        return listAllFix(
          index,
          finding.paths.map(
            (path) => notes.find((note) => note.path === path) ?? { path, title: path },
          ),
        );
      const { version } = index;
      const { before, after, token } = await api.previewMemoryIndexLink(finding.path, version);
      if (before === after) return [];
      return [{ id: 'index', changes: [{ path: index.path, before, after, version }], token }];
    }
    case 'duplicate':
      return duplicateFixes(
        finding,
        await Promise.all(Array.from(new Set(finding.paths)).map(api.readMemoryNote)),
      );
    default:
      return [];
  }
}

/** Resolves to the last note whose change log.md could not record, if any. */
async function writeAll(changes: NoteChange[]) {
  let unlogged: MemoryNote | undefined;
  for (const { path, after, version } of changes) {
    const saved = await api.writeMemoryNote(path, after, version);
    if (saved.log_error) unlogged = saved;
  }
  return unlogged;
}

/** Writes a fix and returns the way back. Each write is refused if its note has changed, and then the
 *  ones already made are taken back, so a fix is never left halfway. */
async function writeFix(
  finding: MemoryFinding,
  fix: NoteFix,
): Promise<{ back: NoteChange[]; unlogged?: MemoryNote }> {
  const { keeps } = fix;
  if (keeps && (await api.readMemoryNote(keeps.path)).version !== keeps.version)
    throw new ApiError(409, 'changed', { code: 'memory_conflict' });
  const back: NoteChange[] = [];
  let unlogged: MemoryNote | undefined;
  try {
    for (const { path, before, after, version } of fix.changes) {
      const saved = fix.token
        ? await api.linkMemoryIndex(finding.path, version, fix.token)
        : await api.writeMemoryNote(path, after, version, true);
      if (saved.log_error) unlogged = saved;
      back.unshift({ path, before: after, after: before, version: saved.version });
    }
  } catch (err) {
    await writeAll(back);
    throw err;
  }
  return { back, unlogged };
}

/** What can be done about one finding, and doing it. */
export function useNoteFix(finding: MemoryFinding | undefined, notes: MemoryNote[]) {
  const t = useT();
  const { toast } = useToast();
  const warnLog = useLogWarning();
  const client = useQueryClient();
  const [picked, setPicked] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const key = finding ? findingKey(finding) : '';
  const query = useQuery({
    queryKey: queryKeys.memory.fix(key),
    queryFn: () => readFixes(finding!, notes),
    enabled: !!finding,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  const fixes = finding ? (query.data ?? []) : [];
  // A review date is never picked for the reader.
  const choose = finding?.code === 'review_due' && fixes.length > 1;
  const fix = fixes.find((item) => item.id === picked[key]) ?? (choose ? undefined : fixes[0]);

  const run = async <T>(write: () => Promise<T>): Promise<T | undefined> => {
    if (busy) return;
    setBusy(true);
    try {
      return await write();
    } catch (err) {
      toast(
        err instanceof ApiError && err.code === 'memory_conflict'
          ? t('memory.fix.changed')
          : memoryErrorMessage(err, t),
        'error',
      );
    } finally {
      // Also after a refusal: the notes moved on, and the next try has to start from them.
      await invalidate(client, 'memoryNotesChanged').catch(() => {});
      setBusy(false);
    }
  };
  return {
    fixes,
    fix,
    pick: (id: string) => setPicked((prev) => ({ ...prev, [key]: id })),
    loading: !!finding && query.isPending,
    /** Nothing may be written from a reading that is being replaced. */
    ready: !!fix && !query.isFetching && !query.error,
    error:
      query.error instanceof ApiError && query.error.code === 'memory_conflict'
        ? new Error(t('memory.fix.changed'))
        : query.error,
    busy,
    /** Resolves to the way back, or nothing when it failed. */
    apply: () =>
      run(async () => {
        if (!finding || !fix) return Promise.reject();
        const { back, unlogged } = await writeFix(finding, fix);
        if (unlogged) warnLog(unlogged);
        return back;
      }),
    undo: (changes: NoteChange[]) =>
      run(async () => {
        const unlogged = await writeAll(changes);
        if (unlogged) warnLog(unlogged);
        return true;
      }),
  };
}
