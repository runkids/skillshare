import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { RotateCcw } from 'lucide-react';
import { hooksApi, type HookBackup } from '../../api/hooks';
import { formatDateTime, useI18n } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import HooksPreview from './HooksPreview';
import { backupTime } from './hooksView';
import { queryKeys } from '../../lib/queryKeys';

interface Props {
  backups: HookBackup[];
  initialId?: string;
  onClose: () => void;
  onRestored: (id: string) => void;
}

/** Pick a backup, read what restoring would change, then apply that exact plan. */
export default function HooksRestoreDialog({ backups, initialId, onClose, onRestored }: Props) {
  const { t, locale } = useI18n();
  const [selected, setSelected] = useState(initialId ?? backups[0]?.id ?? '');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const preview = useQuery({
    queryKey: queryKeys.hooksRestorePreview(selected),
    queryFn: () => hooksApi.previewRestore(selected),
    enabled: Boolean(selected),
    gcTime: 0,
    retry: false,
  });
  const title = t('hooks.backups');

  const restore = async () => {
    if (!preview.data) return;
    setBusy(true);
    setError('');
    try {
      await hooksApi.restore(selected, preview.data.revision);
      onRestored(selected);
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={busy}
      ariaLabel={title}
      className="!max-w-[680px]"
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div className="db">
        <div
          role="radiogroup"
          aria-label={title}
          className="ss-list max-h-[32vh] overflow-auto !shadow-none"
        >
          {backups.map((b) => {
            const on = b.id === selected;
            return (
              <button
                key={b.id}
                type="button"
                role="radio"
                aria-checked={on}
                className={`ss-r w-full !min-h-[46px] text-left ${on ? 'sel' : ''}`}
                onClick={() => setSelected(b.id)}
                disabled={busy}
              >
                <span className="ss-first">
                  <span className="ss-lead">
                    <span className={`ss-chk rad ${on ? 'on' : ''}`} />
                    <AgentTile target={b.target} />
                  </span>
                  <span className="flex min-w-0 flex-1 flex-col gap-px">
                    <span
                      dir="ltr"
                      className="truncate font-mono text-[13px] rtl:text-right"
                      title={b.path}
                    >
                      {shortenHome(b.path)}
                    </span>
                    <span className="text-xs text-ink-3">
                      {formatDateTime(b.time ? new Date(b.time) : backupTime(b.id), locale, {
                        weekday: 'short',
                        day: 'numeric',
                        month: 'short',
                        hour: '2-digit',
                        minute: '2-digit',
                      })}
                    </span>
                  </span>
                </span>
              </button>
            );
          })}
        </div>
        <div className="ss-fld">
          <span className="text-[13px] font-semibold">{t('mcp.restorePreview')}</span>
          {preview.isPending ? (
            <CodeSkeleton />
          ) : preview.error || error ? (
            <div className="ss-note bad" role="alert">
              <span className="flex-1 whitespace-pre-wrap">{error || preview.error?.message}</span>
            </div>
          ) : (
            preview.data && <HooksPreview plan={preview.data} />
          )}
          <span className="hp">
            {t('hooks.restoreHint')} {t('hooks.backupsHint')}
          </span>
        </div>
      </div>
      <div className="df">
        <span className="flex-1" />
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.close')}
        </Button>
        <Button
          variant="primary"
          loading={busy}
          disabled={!preview.data || preview.data.blocked}
          onClick={() => void restore()}
        >
          <RotateCcw size={15} />
          {t('mcp.restoreFile')}
        </Button>
      </div>
    </DialogShell>
  );
}
