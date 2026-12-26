import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import type { InstructionsMode } from '../../api/client';
import { useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import ConfirmDialog from '../ConfirmDialog';
import FileChange from '../FileChange';
import { useReturnFocus } from '../memory/useReturnFocus';
import Spinner from '../Spinner';
import { useToast } from '../Toast';
import {
  hasOwnContent,
  instructionsErrorMessage,
  instructionsWarningMessage,
  managedMode,
} from './instructionsView';

export interface ModeChange {
  /** A target, or the stored folder of another location. */
  on: { target: string } | { path: string };
  /** How the page names it. */
  label: string;
  /** Its instruction file. */
  file: string;
  /** What it uses now, and what it is asked to use. */
  from: string;
  mode: InstructionsMode;
}

/** Shows what another way of getting name does to a file, then writes exactly that. */
export default function ModeDialog({
  name,
  on,
  label,
  file,
  from,
  mode,
  onClose,
}: ModeChange & { name: string; onClose: () => void }) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  useReturnFocus(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const {
    data,
    error: refused,
    isFetching,
  } = useQuery({
    queryKey: queryKeys.instructions.modePreview(name, on, mode),
    queryFn: () => api.previewSharedInstructionsMode(name, on, mode),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  const ready = !!data && !isFetching && !refused;

  const apply = async () => {
    if (!ready || busy) return;
    setBusy(true);
    setError('');
    try {
      const { warnings } = await api.setSharedInstructionsMode(name, on, mode, data.token);
      warnings?.forEach((w) => toast(instructionsWarningMessage(w, t), 'warning'));
      toast(t('instructions.mode.changed', { target: label, name, mode }), 'success');
      onClose();
    } catch (err) {
      setError(
        err instanceof ApiError && err.code === 'instructions_preview_stale'
          ? t('memory.guidanceStale')
          : instructionsErrorMessage(err, t),
      );
    } finally {
      // Also after a refusal: the preview has to show the file as it is now.
      void invalidate(client, 'instructionsChanged');
      setBusy(false);
    }
  };
  const replacesOwn =
    managedMode(from) && !managedMode(mode) && data?.changes.some((c) => hasOwnContent(c.before));
  const problem = error || (refused && instructionsErrorMessage(refused, t));
  return (
    <ConfirmDialog
      open
      wide
      title={t('instructions.mode.change.title', { target: label, name })}
      confirmText={t('instructions.mode.change.confirm', { mode })}
      loading={busy}
      disabled={!ready}
      onConfirm={() => void apply()}
      onCancel={onClose}
      message={
        <div className="flex flex-col gap-3">
          {problem && (
            <div role="alert" className="ss-note bad">
              {problem}
            </div>
          )}
          <p className="text-[13.5px] leading-relaxed">
            <span className="ss-tag me-2">{mode}</span>
            {t(`instructions.mode.${mode}`, { name, file: fileName(file) })}
          </p>
          {replacesOwn && (
            <p className="ss-note warn">
              {t('instructions.mode.change.replaces', { file: fileName(file) })}
            </p>
          )}
          {data
            ? data.changes.map((c) => (
                <FileChange key={c.path} path={c.path} before={c.before} after={c.after} />
              ))
            : !refused && <Spinner className="self-center" />}
          <p className="text-[12.5px] text-ink-3">{t('instructions.own.backup')}</p>
        </div>
      }
    />
  );
}
