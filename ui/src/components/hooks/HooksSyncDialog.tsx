import { useState } from 'react';
import { AlertCircle, CircleCheck } from 'lucide-react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { hooksApi, type HookChange, type HookEntry, type HookMutation } from '../../api/hooks';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import HooksPreview from './HooksPreview';
import { rootPlan } from './hooksView';
import { invalidate } from '../../lib/queryEvents';

/**
 * Confirm, then write. The dialog previews afresh and applies exactly that plan, so a source or native
 * file that changed since the page loaded is refused, not overwritten.
 */
export default function HooksSyncDialog({
  project,
  takeover,
  canTakeOver,
  onClose,
  onSynced,
}: {
  project?: string;
  /** Replace this hook's conflicting native outputs. That plan applies as a whole, since `replace` is not kept in the source. */
  takeover?: { name: string; entry: HookEntry; rows?: string[] };
  /** Offered on the conflicts of a sync: stages take-over for that hook in this preview. */
  canTakeOver?: (c: HookChange) => boolean;
  onClose: () => void;
  /** After a write went through. */
  onSynced?: () => void;
}) {
  const t = useT();
  const cache = useQueryClient();
  const [replacing, setReplacing] = useState<string[]>(() => (takeover ? [takeover.name] : []));
  const rows = takeover && replacing.includes(takeover.name) ? (takeover.rows ?? []) : [];
  const picked = rows.length > 0 && { replaceRows: rows };
  const mutation: HookMutation =
    replacing.length === 1 && takeover && replacing[0] === takeover.name
      ? {
          ...(project && { project }),
          name: takeover.name,
          entry: takeover.entry,
          replace: true,
          ...picked,
        }
      : replacing.length > 0
        ? { ...(project && { project }), replaceNames: replacing, ...picked }
        : {};
  const {
    data: plan,
    error: previewError,
    isPending,
  } = useQuery({
    queryKey: queryKeys.hooksSyncPreview(project ?? '', replacing, rows),
    queryFn: () => hooksApi.preview(mutation),
    gcTime: 0,
    retry: false,
  });
  // A project sees and is blocked by only its own root, takeover included; the revision is still the whole plan's.
  const view = plan && rootPlan(plan, project);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);
  const canStage = canTakeOver
    ? (c: HookChange) => !replacing.includes(c.name) && canTakeOver(c)
    : undefined;
  const remainingTakeovers = canStage
    ? [...new Set((view?.changes ?? []).filter(canStage).map((c) => c.name))]
    : [];
  const stageTakeover = canStage
    ? (name: string) => setReplacing((prev) => (prev.includes(name) ? prev : [...prev, name]))
    : undefined;

  const sync = async () => {
    if (!plan) return;
    setRunning(true);
    setError('');
    try {
      // A project writes only its own root; the global scope writes the whole plan, as the MCP box does.
      if (project && replacing.length === 0) await hooksApi.syncProject(project, plan.revision);
      else await hooksApi.configure(mutation, plan.revision, true);
      setDone(true);
      onSynced?.();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setRunning(false);
      void invalidate(cache, 'hooksSynced');
    }
  };
  const title =
    replacing.length === 1
      ? t('hooks.takeoverTitle', { name: replacing[0] })
      : replacing.length > 1
        ? t('hooks.takeover')
        : t('hooks.syncButton');
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="2xl"
      preventClose={running}
      ariaLabel={title}
    >
      <DialogHeader
        title={done ? t('syncPreview.titleComplete') : title}
        subtitle={
          !done
            ? replacing.length > 0
              ? t('hooks.takeoverMessage')
              : t(project ? 'hooks.syncDialog.subtitle' : 'hooks.syncDialog.globalSubtitle')
            : null
        }
      />
      <div className="db">
        {done ? (
          <div className="ss-note inf">
            <CircleCheck size={16} />
            <span className="flex-1">{t('hooks.syncDialog.done')}</span>
          </div>
        ) : isPending ? (
          <CodeSkeleton />
        ) : (
          view && <HooksPreview plan={view} canTakeOver={canStage} onTakeover={stageTakeover} />
        )}
        {(previewError || error) && (
          <div className="ss-note bad" role="alert">
            <AlertCircle size={16} />
            <span className="flex-1 whitespace-pre-wrap">{previewError?.message ?? error}</span>
          </div>
        )}
      </div>
      <div className="df">
        {done ? (
          <Button variant="primary" onClick={onClose}>
            {t('syncPreview.closeButton')}
          </Button>
        ) : (
          <>
            <Button variant="secondary" onClick={onClose} disabled={running}>
              {t('syncPreview.cancelButton')}
            </Button>
            {/* A refused write means the plan moved: close and reopen for a fresh one rather than retry it. */}
            {!error && remainingTakeovers.length > 0 && (
              <Button
                variant="secondary"
                disabled={running}
                onClick={() =>
                  setReplacing((prev) => [...new Set([...prev, ...remainingTakeovers])])
                }
              >
                {t('hooks.takeover')}
              </Button>
            )}
            {!error && (
              <Button
                onClick={() => void sync()}
                loading={running}
                disabled={!view || view.blocked}
              >
                {t('syncPreview.syncNowButton')}
              </Button>
            )}
          </>
        )}
      </div>
    </DialogShell>
  );
}
