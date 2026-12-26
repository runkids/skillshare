import { useState } from 'react';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import { plural, useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import { FilePane } from '../FileChange';
import { useReturnFocus } from '../memory/useReturnFocus';
import OptionList from '../OptionList';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { useToast } from '../Toast';
import {
  instructionsErrorMessage,
  instructionsWarningMessage,
  lineCount,
} from './instructionsView';

type How = 'keep' | 'replace';

/** Asks what happens to the content a target already has before it is connected to name. */
export default function ConnectOwnDialog({
  name,
  target,
  path,
  fileLinks,
  onClose,
}: {
  name: string;
  target: string;
  /** The target's instruction file. */
  path: string;
  fileLinks: boolean;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  useReturnFocus(true);
  const [how, setHow] = useState<How>('keep');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const mode = how === 'keep' ? 'prepend' : fileLinks ? 'symlink' : 'copy';
  const plan = useQuery({
    queryKey: queryKeys.instructions.assignPreview(target, [name], mode),
    queryFn: () => api.previewSharedAssign([target], [name], mode),
    placeholderData: keepPreviousData,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  // The token must be the one for the option picked now, never for the one before.
  const ready = !!plan.data && !plan.isPlaceholderData && !plan.isFetching && !plan.error;
  const change = plan.data?.changes[0];
  const count = change ? lineCount(change.before) : 0;
  const file = fileName(path);

  const apply = async () => {
    if (!ready || busy) return;
    setBusy(true);
    setError('');
    try {
      const res = await api.applySharedAssign([target], [name], mode, plan.data!.token);
      res.warnings?.forEach((w) => toast(instructionsWarningMessage(w, t), 'warning'));
      if (!res.success) {
        setError(res.errors.join('; '));
        return;
      }
      toast(t('instructions.shared.assigned', { targets: target, files: name }), 'success');
      onClose();
    } catch (err) {
      setError(
        err instanceof ApiError && err.code === 'instructions_preview_stale'
          ? t('memory.guidanceStale')
          : instructionsErrorMessage(err, t),
      );
    } finally {
      // Also after a refusal: the preview has to show the files as they are now.
      void invalidate(client, 'instructionsChanged');
      setBusy(false);
    }
  };

  const hint = (key: 'keepHint' | 'replaceLink' | 'replaceCopy') =>
    t(plural(`instructions.own.${key}`, count), { file, count });
  return (
    <SplitDialog
      title={t('instructions.own.title', { target })}
      busy={busy}
      onClose={onClose}
      pane={
        change ? (
          <FilePane
            path={change.path}
            before={change.before}
            after={change.after}
            note={
              change.link_to
                ? `→ ${shortenHome(change.link_to)}`
                : t(how === 'keep' ? 'instructions.own.both' : 'instructions.own.backedUp')
            }
          />
        ) : (
          <div className="grid flex-1 place-items-center p-10">
            {plan.isFetching && <Spinner />}
          </div>
        )
      }
      footer={
        <>
          <span className="min-w-[160px] flex-1 text-[12.5px] text-ink-3">
            {t('instructions.own.backup')}
          </span>
          <Button variant="ghost" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" onClick={() => void apply()} loading={busy} disabled={!ready}>
            {t('instructions.own.confirm')}
          </Button>
        </>
      }
    >
      {(error || plan.error) && (
        <div role="alert" className="ss-note bad">
          {error || instructionsErrorMessage(plan.error, t)}
        </div>
      )}
      <p className="text-[13.5px] leading-relaxed">
        {t(plural('instructions.own.question', count), { count, name })}
      </p>
      <OptionList<How>
        value={how}
        onChange={setHow}
        disabled={busy}
        options={[
          {
            value: 'keep',
            label: t('instructions.own.keep'),
            tag: 'prepend',
            description: hint('keepHint'),
          },
          {
            value: 'replace',
            label: t('instructions.own.replace'),
            tag: fileLinks ? 'symlink' : 'copy',
            description: hint(fileLinks ? 'replaceLink' : 'replaceCopy'),
          },
        ]}
      />
    </SplitDialog>
  );
}
