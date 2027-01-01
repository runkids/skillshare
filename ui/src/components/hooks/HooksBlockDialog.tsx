import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle } from 'lucide-react';
import { hooksApi, type HookExternalRule } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import HooksPreview from './HooksPreview';
import { rulePattern } from './hooksExternal';
import { writes } from './hooksView';

/** Blocking writes every pending change, so all of them are shown, the blocked removals first. */
export default function HooksBlockDialog({
  name,
  rules,
  onClose,
  onBlocked,
}: {
  name: string;
  rules: HookExternalRule[];
  onClose: () => void;
  onBlocked: (synced: boolean) => void;
}) {
  const t = useT();
  const cache = useQueryClient();
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const {
    data: plan,
    error: previewError,
    isFetching,
    refetch,
  } = useQuery({
    queryKey: queryKeys.hooksBlockPreview(rules.map(rulePattern).join('\n')),
    queryFn: () => hooksApi.preview({ block: rules }),
    gcTime: 0,
  });
  const changes = plan?.changes ?? [];
  const removed = changes.filter((c) => c.blocked && writes(c)).length;
  const sorted = [...changes].sort(
    (a, b) => Number(Boolean(b.blocked)) - Number(Boolean(a.blocked)),
  );

  const block = async (sync: boolean) => {
    if (!plan) return;
    setRunning(true);
    setError('');
    try {
      await hooksApi.configure({ block: rules }, plan.revision, sync);
      void invalidate(cache, 'hooksChanged');
      if (sync) void invalidate(cache, 'hooksSynced');
      onBlocked(sync);
    } catch (e) {
      setError((e as Error).message);
      void invalidate(cache, 'hooksChanged');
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
      maxWidth="2xl"
      preventClose={running}
      ariaLabel={t('hooks.board.blockTitle', { name })}
    >
      <DialogHeader title={t('hooks.board.blockTitle', { name })} />
      <div className="db">
        {!plan && isFetching && <CodeSkeleton />}
        {plan && <HooksPreview plan={{ ...plan, changes: sorted }} />}
        <p className="text-[13px] text-ink-2">{t('hooks.board.blockSubtitle')}</p>
        <p className="text-[13px] text-ink-2">{t('hooks.board.blockGap')}</p>
        <p className="text-[13px] text-ink-2">{t('hooks.board.blockNeeds')}</p>
        {plan?.blocked && (
          <div className="ss-note warn">
            <AlertCircle size={16} />
            <span className="flex-1">{t('hooks.board.blockHeld')}</span>
          </div>
        )}
        {(previewError || error) && (
          <div className="ss-note bad" role="alert">
            <AlertCircle size={16} />
            <span className="flex-1 whitespace-pre-wrap">{error || previewError?.message}</span>
          </div>
        )}
      </div>
      <div className="df">
        <Button variant="secondary" onClick={onClose} disabled={running}>
          {t('common.cancel')}
        </Button>
        {plan?.blocked ? (
          <Button variant="danger" loading={running} onClick={() => void block(false)}>
            {t('hooks.board.blockSaveOnly')}
          </Button>
        ) : (
          <Button
            variant="danger"
            loading={running}
            disabled={!plan || isFetching}
            onClick={() => void block(true)}
          >
            {removed
              ? t(plural('hooks.board.blockRemove', removed), { count: removed })
              : t('hooks.board.block')}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}
