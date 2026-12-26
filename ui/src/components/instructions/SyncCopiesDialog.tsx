import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import FileChange from '../FileChange';
import ProblemDialog from '../ProblemDialog';
import Spinner from '../Spinner';
import { useReturnFocus } from '../memory/useReturnFocus';
import { useToast } from '../Toast';
import { blockMode, instructionsErrorMessage } from './instructionsView';

/** Shows what a sync of a shared file writes, then writes exactly that. */
export default function SyncCopiesDialog({
  name,
  targets,
  labels = targets,
  onClose,
}: {
  name: string;
  /** Targets, or the stored folder of another location. */
  targets: string[];
  /** How the page names them. */
  labels?: string[];
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  useReturnFocus(true);
  const [busy, setBusy] = useState(false);
  const { data, error, isFetching } = useQuery({
    queryKey: queryKeys.instructions.syncPreview(name, targets),
    queryFn: () => api.previewSharedSync(name, targets),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  const changes = data?.changes ?? [];
  const list = labels.join(t('instructions.shared.listSep'));
  const copies =
    changes.length > 0 &&
    changes.every((c) => (c.mode === 'copy' || blockMode(c.mode)) && !c.created && !c.edited);
  const sync = async () => {
    if (!data || busy) return;
    setBusy(true);
    try {
      await api.applySharedSync(name, targets, data.token);
      toast(t('instructions.shared.synced', { name, targets: list }), 'success');
      onClose();
    } catch (err) {
      toast(
        err instanceof ApiError && err.code === 'instructions_preview_stale'
          ? t('memory.guidanceStale')
          : instructionsErrorMessage(err, t),
        'error',
      );
    } finally {
      // Also after a refusal: the files moved on, and the preview has to show them as they are.
      void invalidate(client, 'instructionsChanged');
      setBusy(false);
    }
  };
  return (
    <ProblemDialog
      title={t('instructions.sync.title')}
      problem={t('instructions.sync.problem', { targets: list, name })}
      reason={t(copies ? 'instructions.sync.reasonCopy' : 'instructions.sync.reason', { name })}
      confirmText={t(plural('instructions.sync.confirm', targets.length), {
        count: targets.length,
      })}
      onConfirm={() => void sync()}
      onClose={onClose}
      busy={busy}
      disabled={isFetching || !!error || changes.length === 0}
    >
      <div className="flex flex-col gap-2">
        <h3 className="text-[13px] font-semibold">
          {t(plural('problem.changes', Math.max(changes.length, 1)), { count: changes.length })}
        </h3>
        {error ? (
          <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
        ) : !data ? (
          <Spinner className="self-center" />
        ) : (
          changes.map((change) => (
            <FileChange
              key={change.path}
              path={change.path}
              before={change.before}
              after={change.after}
              note={change.edited ? t('instructions.sync.edited') : undefined}
            />
          ))
        )}
        {changes.length > 0 && (
          <p className="text-[12.5px] text-ink-3">{t('instructions.sync.backup')}</p>
        )}
      </div>
    </ProblemDialog>
  );
}
