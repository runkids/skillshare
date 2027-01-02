import { useState } from 'react';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle } from 'lucide-react';
import { hooksApi, type HookResult } from '../../api/hooks';
import { ApiError } from '../../api/http';
import { SHORT_WAIT, useSlow } from '../../hooks/useSlow';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { uniq } from '../../lib/uniq';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import { useToast } from '../Toast';
import { FileDiff } from './HooksPreview';
import {} from './hooksBoardData';
import type { ModelHook } from './hooksModel';
import { keyLabel } from './hooksView';

/** Takes hooks Skillshare does not manage out of their files, a file at a time, after showing each change. */
export default function HooksDropDialog({
  title,
  hooks,
  accounts,
  onClose,
  onRemoved,
}: {
  title: string;
  /** Removable hooks only. */
  hooks: ModelHook[];
  accounts: Record<string, string>;
  onClose: () => void;
  onRemoved: (count: number, partial: boolean, backupIds: string[]) => void;
}) {
  const t = useT();
  const cache = useQueryClient();
  const { toast } = useToast();
  const files = uniq(hooks.map((h) => h.path));
  const [skipped, setSkipped] = useState<string[]>([]);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const ids = uniq(hooks.filter((h) => !skipped.includes(h.path)).map((h) => h.id));
  const {
    data: plan,
    error: previewError,
    isFetching,
    refetch,
  } = useQuery({
    queryKey: queryKeys.hooksDropPreview(ids),
    queryFn: () => hooksApi.previewDrop(ids),
    enabled: ids.length > 0,
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  // Each tick asks for a new preview; a short wait must not push a skeleton in and out below the files.
  const slow = useSlow(isFetching, SHORT_WAIT);

  const remove = async () => {
    if (!plan) return;
    setRunning(true);
    setError('');
    try {
      const result = await hooksApi.applyDrop(ids, plan.revision);
      void invalidate(cache, 'hooksSynced');
      const planned = uniq((plan.files ?? []).map((f) => f.path)).length;
      onRemoved(ids.length, result.applied.length < planned, result.backupIds);
    } catch (e) {
      // A later file failed: what was already written has its backups, so lead to them.
      const done = e instanceof ApiError ? (e.data as { result?: HookResult })?.result : undefined;
      if (done?.applied?.length) {
        void invalidate(cache, 'hooksSynced');
        toast((e as Error).message, 'error');
        onRemoved(ids.length, true, done.backupIds);
        return;
      }
      // The files moved on since the preview: show the new one before anything is written.
      const stale = e instanceof ApiError && e.status === 409;
      setError(stale ? t('hooks.board.drop.stale') : (e as Error).message);
      void invalidate(cache, 'hooksSynced');
      void refetch();
    } finally {
      setRunning(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="3xl"
      preventClose={running}
      ariaLabel={title}
    >
      <DialogHeader title={title} />
      <div className="db">
        {files.map((path) => {
          const own = hooks.filter((h) => h.path === path);
          const diff = plan?.files?.find((f) => f.path === path);
          const picked = !skipped.includes(path);
          return (
            <section key={path} className="ss-box !p-0 overflow-hidden">
              <div className="flex items-center gap-2.5 px-3 py-2.5">
                <Checkbox
                  checked={picked}
                  disabled={running}
                  label={t('hooks.board.drop.file', {
                    path: shortenHome(path),
                    agent: keyLabel(accounts, own[0].key),
                  })}
                  hideLabel
                  onChange={(on) =>
                    setSkipped(on ? skipped.filter((p) => p !== path) : [...skipped, path])
                  }
                />
                <AgentTile target={own[0].agent} size="md" />
                <code
                  dir="ltr"
                  className="min-w-0 flex-1 font-mono text-xs [overflow-wrap:anywhere] rtl:text-right"
                >
                  {shortenHome(path)}
                </code>
                <span className="shrink-0 text-xs text-ink-2">
                  {picked
                    ? t(plural('hooks.board.hookCount', own.length), { count: own.length })
                    : t('hooks.board.drop.untouched')}
                </span>
              </div>
              {picked && diff && <FileDiff file={diff} untouched={[]} index={0} total={1} />}
            </section>
          );
        })}
        {(slow || (!plan && isFetching)) && <CodeSkeleton />}
        {(previewError || error) && (
          <div className="ss-note bad" role="alert">
            <AlertCircle size={16} />
            <span className="flex-1 whitespace-pre-wrap">{error || previewError?.message}</span>
          </div>
        )}
      </div>
      <div className="df">
        <span className="flex-1 text-xs text-ink-3">{t('hooks.board.drop.backup')}</span>
        <Button variant="secondary" onClick={onClose} disabled={running}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="danger"
          loading={running}
          disabled={!ids.length || !plan || plan.blocked || isFetching}
          onClick={() => void remove()}
        >
          {t(plural('hooks.board.drop.confirm', ids.length), { count: ids.length })}
        </Button>
      </div>
    </DialogShell>
  );
}
