import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { useToast } from '../Toast';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { findingKey } from './memoryView';
import { brokenLinkFixes, duplicateFixes, listAllFix } from './noteFixes';
import type { NoteChange, NoteFix } from './noteFixes';

/** Reads the notes again before a fix is offered, so it starts from what is on disk. */
async function readFixes(finding: MemoryFinding, notes: MemoryNote[]): Promise<NoteFix[]> {
  switch (finding.code) {
    case 'review_due': {
      const { review, start } = finding;
      if (!review || !start) return [];
      const { path, version, content: before = '' } = await api.readMemoryNote(finding.path);
      const lines = before.split('\n');
      const line = lines[start - 1];
      if (version !== review.version || line?.trimEnd() !== `> Verified: ${review.verified}`)
        throw new ApiError(409, 'changed', { code: 'memory_conflict' });
      lines[start - 1] = line.replace(review.verified, review.today);
      return [{ id: 'verify', changes: [{ path, version, before, after: lines.join('\n') }] }];
    }
    case 'broken_link':
      return brokenLinkFixes(
        await api.readMemoryNote('INDEX.md'),
        finding.target ?? '',
        notes.filter((note) => !note.archived).map((note) => note.path),
      );
    case 'archived_link':
      return brokenLinkFixes(
        await api.readMemoryNote('INDEX.md'),
        finding.target ?? '',
        [],
        'archived',
      );
    case 'unindexed': {
      const index = await api.readMemoryNote('INDEX.md');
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
      return [{ id: 'index', changes: [{ path: 'INDEX.md', before, after, version }], token }];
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

async function writeAll(changes: NoteChange[]) {
  for (const { path, after, version } of changes) await api.writeMemoryNote(path, after, version);
}

/** Writes a fix and returns the way back. Each write is refused if its note has changed, and then the
 *  ones already made are taken back, so a fix is never left halfway. */
async function writeFix(finding: MemoryFinding, fix: NoteFix): Promise<NoteChange[]> {
  const { keeps } = fix;
  if (keeps && (await api.readMemoryNote(keeps.path)).version !== keeps.version)
    throw new ApiError(409, 'changed', { code: 'memory_conflict' });
  const back: NoteChange[] = [];
  try {
    for (const { path, before, after, version } of fix.changes) {
      const saved = fix.token
        ? await api.linkMemoryIndex(finding.path, version, fix.token)
        : await api.writeMemoryNote(path, after, version);
      back.unshift({ path, before: after, after: before, version: saved.version });
    }
  } catch (err) {
    await writeAll(back);
    throw err;
  }
  return back;
}

/** What can be done about one finding, and doing it. */
export function useNoteFix(finding: MemoryFinding | undefined, notes: MemoryNote[]) {
  const t = useT();
  const { toast } = useToast();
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
  const fix = fixes.find((item) => item.id === picked[key]) ?? fixes[0];

  const run = async <T>(write: () => Promise<T>): Promise<T | undefined> => {
    if (busy) return;
    setBusy(true);
    try {
      return await write();
    } catch (err) {
      toast(
        err instanceof ApiError && err.code === 'memory_conflict'
          ? t('memory.fix.changed')
          : instructionsErrorMessage(err, t),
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
    apply: () => run(() => (finding && fix ? writeFix(finding, fix) : Promise.reject())),
    undo: (changes: NoteChange[]) =>
      run(async () => {
        await writeAll(changes);
        return true;
      }),
  };
}
