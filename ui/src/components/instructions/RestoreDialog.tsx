import { useState } from 'react';
import { useQueries, useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import type { SharedInstructionsTarget } from '../../api/client';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { FilePane } from '../FileChange';
import { targetLabel } from '../mcp/mcpView';
import { useReturnFocus } from '../memory/useReturnFocus';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { useToast } from '../Toast';
import { instructionsErrorMessage, pickedMode, usesOf } from './instructionsView';

/**
 * Takes name off targets after showing what each file goes back to. Targets that
 * keep the same other shared files are one request, with the token of its preview.
 */
export default function RestoreDialog({
  name,
  targets,
  memory,
  onDone,
  onClose,
}: {
  name: string;
  targets: SharedInstructionsTarget[];
  /** The shared file holds the memory guidance, which these targets then lose. */
  memory: boolean;
  onDone: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  useReturnFocus(true);
  const [picked, setPicked] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const attached = (tg: SharedInstructionsTarget) => tg.assigned.find((a) => a.name === name)!;
  // The server cannot preview a path a folder is in the way of; those are restored without one.
  const groups = new Map<string, { names: string[]; extras: string[] }>();
  for (const tg of targets) {
    if (attached(tg).reason) continue;
    const extras = usesOf(tg).filter((n) => n !== name);
    const key = JSON.stringify(extras);
    const group = groups.get(key) ?? { names: [], extras };
    group.names.push(tg.name);
    groups.set(key, group);
  }
  const requests = [...groups.values()];
  const plans = useQueries({
    queries: requests.map((g) => ({
      queryKey: queryKeys.instructions.assignPreview(g.names.join('\n'), g.extras),
      queryFn: () => api.previewSharedAssign(g.names, g.extras),
      staleTime: 0,
      gcTime: 0,
      retry: false,
    })),
  });
  const ready = plans.every((p) => !!p.data && !p.isFetching && !p.error);
  const planError = plans.find((p) => p.error)?.error;
  const changes = plans.flatMap((p) => p.data?.changes ?? []);

  const shown = targets.find((tg) => tg.name === picked) ?? targets[0];
  const shownMode = shown ? pickedMode(attached(shown).mode) : '';
  // Edits made to a linked or copied file after connecting are backed up, not put back.
  const record = useQuery({
    queryKey: queryKeys.instructions.restorePreview(name, shown?.name ?? ''),
    queryFn: () => api.getSharedRestorePreview(name, shown.name),
    enabled: !!shown && (shownMode === 'symlink' || shownMode === 'copy'),
    gcTime: 0,
  });
  if (!shown) return null;

  const label = (tg: SharedInstructionsTarget) => (tg.rider_of ? targetLabel(tg.name) : tg.name);
  const line = (tg: SharedInstructionsTarget) => {
    const { reason, mode } = attached(tg);
    if (reason)
      return t(
        reason === 'directory' ? 'instructions.hint.directory' : 'instructions.hint.folderLink',
      );
    const change = changes.find((c) => c.target === tg.name);
    if (!change) return ready ? t('instructions.off.unchanged') : '…';
    if (change.deleted) return t('instructions.off.deleted');
    if (mode === 'import' || mode === 'prepend' || mode === 'append')
      return t(`instructions.off.${mode}`);
    return t('instructions.off.restore');
  };

  const apply = async () => {
    if (!ready || busy) return;
    setBusy(true);
    setError('');
    // What is on screen now; nothing else is written.
    const seen = plans.map((p) => p.data!);
    const done: string[] = [];
    const stale = () => new ApiError(409, '', { code: 'instructions_preview_stale' });
    try {
      for (const [i, g] of requests.entries()) {
        let { token } = seen[i];
        // Each write outdates the tokens of the rest, so ask again and go on only if nothing differs.
        if (i > 0) {
          const next = await api.previewSharedAssign(g.names, g.extras);
          if (JSON.stringify(next.changes) !== JSON.stringify(seen[i].changes)) throw stale();
          token = next.token;
        }
        const res = await api.applySharedAssign(g.names, g.extras, undefined, token);
        if (!res.success) throw new Error(res.errors.join('; '));
        done.push(...g.names);
      }
      for (const tg of targets.filter((x) => attached(x).reason)) {
        const res = await api.restoreSharedInstructions(name, tg.name);
        if (!res.success) throw new Error(res.errors.join('; '));
        done.push(tg.name);
      }
      onDone();
      onClose();
    } catch (err) {
      setError(
        err instanceof ApiError && err.code === 'instructions_preview_stale'
          ? t('memory.guidanceStale')
          : instructionsErrorMessage(err, t),
      );
    } finally {
      if (done.length)
        toast(
          t('instructions.shared.detached', {
            targets: done.join(t('instructions.shared.listSep')),
            name,
          }),
          'success',
        );
      void invalidate(client, 'instructionsChanged');
      setBusy(false);
    }
  };

  const change = changes.find((c) => c.target === shown.name);
  const pane = change ? (
    change.link_to ? (
      <p className="p-5 text-[13px] [overflow-wrap:anywhere]">
        {t('instructions.off.link', { path: shortenHome(change.link_to) })}
      </p>
    ) : (
      <FilePane
        path={change.path}
        before={change.before}
        after={change.deleted ? '' : change.after}
        note={t(
          change.deleted
            ? 'instructions.off.gone'
            : change.before === change.after
              ? 'instructions.off.unchanged'
              : 'instructions.off.after',
        )}
      />
    )
  ) : (
    <div className="grid flex-1 place-items-center p-10 text-center text-[13px] text-ink-3">
      {!ready && !planError ? <Spinner /> : line(shown)}
    </div>
  );
  const title =
    targets.length === 1
      ? t('instructions.restorePreview.title', { target: label(shown), name })
      : t(plural('instructions.restoreAll.title', targets.length), {
          count: targets.length,
          name,
        });

  return (
    <SplitDialog
      title={title}
      busy={busy}
      onClose={onClose}
      pane={pane}
      footer={
        <>
          <span className="flex-1" />
          <Button variant="ghost" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" onClick={() => void apply()} loading={busy} disabled={!ready}>
            {t('instructions.detail.restore')}
          </Button>
        </>
      }
    >
      {(error || planError) && (
        <div role="alert" className="ss-note bad">
          {error || instructionsErrorMessage(planError, t)}
        </div>
      )}
      <div className="ss-list max-h-[360px] !overflow-y-auto !shadow-none">
        {targets.map((tg) => (
          <button
            key={tg.name}
            type="button"
            aria-pressed={tg.name === shown.name}
            onClick={() => setPicked(tg.name)}
            className={`ss-r link w-full !gap-3 !py-2.5 text-start ${tg.name === shown.name ? 'sel' : ''}`}
          >
            <AgentTile target={tg.name} />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="truncate text-[13px] font-semibold">{label(tg)}</span>
              <span className="text-[12px] text-ink-3">{line(tg)}</span>
              {attached(tg).status === 'modified' && (
                <span className="text-[12px] text-warn">{t('instructions.plan.modified')}</span>
              )}
            </span>
          </button>
        ))}
      </div>
      {record.data?.drift && (
        <p className="text-[12.5px] text-ink-2">
          {t('instructions.restorePreview.drift', { target: label(shown) })}
        </p>
      )}
      {memory && <div className="ss-note warn">{t('instructions.off.memory')}</div>}
    </SplitDialog>
  );
}
