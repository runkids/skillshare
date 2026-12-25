import { useState } from 'react';
import { Trash2 } from 'lucide-react';
import { api, type Target } from '../../api/client';
import { shortenHome } from '../../lib/paths';
import { useT, plural } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';

/** What removal does mirrors handleRemoveTarget: merge links become copies, a whole-folder link becomes a copy (or just goes when it is broken), copies stay. A folder another target uses is left as it is. */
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
  const title = t('targets.remove.title', { name: target.name });
  const remove = async () => {
    setBusy(true);
    setError('');
    try {
      const result = await api.removeTarget(target.name);
      onRemoved(result.warnings ?? []);
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  };
  const sharedWith = target.skillsSharedWith ?? [];
  const effect =
    sharedWith.length > 0
      ? t('targets.remove.shared', {
          path: shortenHome(target.path),
          others: sharedWith.join(', '),
        })
      : target.mode === 'symlink'
        ? t(
            target.status === 'broken' ? 'targets.remove.symlinkBroken' : 'targets.remove.symlink',
            {
              path: shortenHome(target.path),
            },
          )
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
        <Button variant="secondary" onClick={remove} loading={busy}>
          {!busy && <Trash2 size={15} />}
          {t('targets.remove.confirm')}
        </Button>
      </div>
    </DialogShell>
  );
}
