import { useState } from 'react';
import { Trash2 } from 'lucide-react';
import { api, ApiError, type Target } from '../../api/client';
import { shortenHome } from '../../lib/paths';
import { useT, plural } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';

/** What removal does mirrors handleRemoveTarget: merge links become copies, a whole-folder link becomes a copy, copies stay. A folder another target uses is left as it is. Links into a source that is not available go only after the user is told that nothing can be copied back. */
export default function RemoveTargetDialog({
  target,
  onClose,
  onRemoved,
}: {
  target: Target;
  onClose: () => void;
  onRemoved: (warnings: string[]) => void;
}) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const sharedWith = target.skillsSharedWith ?? [];
  // Known up front for a folder link; for skill links the server says so.
  const [unavailable, setUnavailable] = useState(
    sharedWith.length === 0 && target.mode === 'symlink' && target.status === 'broken',
  );
  const [missing, setMissing] = useState('');
  const title = t('targets.remove.title', { name: target.name });
  const remove = async () => {
    setBusy(true);
    setError('');
    try {
      const result = await api.removeTarget(target.name, unavailable);
      onRemoved(result.warnings ?? []);
    } catch (err) {
      if (err instanceof ApiError && err.code === 'source_unavailable') {
        setUnavailable(true);
        setMissing((err.params?.path as string | undefined) ?? '');
      } else setError((err as Error).message);
      setBusy(false);
    }
  };
  const effect = unavailable
    ? t('targets.remove.sourceUnavailable', {
        path: shortenHome(target.path),
        name: target.name,
        action: t('targets.remove.anyway'),
      })
    : sharedWith.length > 0
      ? t('targets.remove.shared', {
          path: shortenHome(target.path),
          others: sharedWith.join(', '),
        })
      : target.mode === 'symlink'
        ? t('targets.remove.symlink', { path: shortenHome(target.path) })
        : target.mode === 'copy'
          ? t('targets.remove.copy')
          : t(plural('targets.remove.merge', target.linkedCount), {
              count: target.linkedCount,
              name: target.name,
            });
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={busy}
      ariaLabel={title}
      className="!max-w-[460px]"
    >
      <DialogHeader
        title={title}
        subtitle={t('targets.remove.subtitle')}
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db !gap-2.5 text-[13.5px] leading-relaxed">
        <p>{effect}</p>
        {missing && (
          <code dir="ltr" className="font-mono text-xs break-all rtl:text-right">
            {missing}
          </code>
        )}
        <p>{t('targets.remove.untouched')}</p>
        {error && (
          <div className="ss-note bad">
            <span className="flex-1">{error}</span>
          </div>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button
          variant={unavailable ? 'danger' : 'secondary'}
          onClick={(e) => {
            // The second click of a double click must not confirm what the first one brought up.
            if (e.detail <= 1) void remove();
          }}
          loading={busy}
        >
          {!busy && <Trash2 size={15} />}
          {t(unavailable ? 'targets.remove.anyway' : 'targets.remove.confirm')}
        </Button>
      </div>
    </DialogShell>
  );
}
