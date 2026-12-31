import { useQuery } from '@tanstack/react-query';
import { Plus, Workflow } from 'lucide-react';
import { api } from '../../api/client';
import { plural, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import type { MemoryDialog } from './memoryDialog';
import { bundleUnlisted } from './memoryView';
import { useMemoryChecks } from './useMemoryChecks';

/** The page header's buttons on the Memory tab. */
export default function MemoryActions({ onOpen }: { onOpen: (dialog: MemoryDialog) => void }) {
  const t = useT();
  const { data, isPending } = useQuery({
    queryKey: queryKeys.memory.list,
    queryFn: () => api.listMemoryNotes(),
    staleTime: staleTimes.extras,
  });
  const first = data?.notes.length === 0;
  // Also when a starter file is gone: that is one of the things it reports.
  const checks = useMemoryChecks(!!data?.notes.length);
  const count = bundleUnlisted(checks.data ?? []).length;
  return (
    <>
      {(checks.data || checks.error) && (
        <Button variant="ghost" onClick={() => onOpen({ kind: 'checks' })}>
          <span className={`ss-st ${count > 0 || checks.error ? 'warn' : 'ok'}`}>
            {checks.error
              ? t('memory.check.failed')
              : count > 0
                ? t(plural('memory.check.count', count), { count })
                : t('memory.check.ok')}
          </span>
        </Button>
      )}
      {!!data?.notes.length && (
        <Button variant="secondary" onClick={() => onOpen({ kind: 'graph' })}>
          <Workflow size={15} />
          {t('memory.graph.title')}
        </Button>
      )}
      {/* Before there is any memory it does what the empty tab offers. */}
      <Button
        variant="primary"
        className={isPending ? 'invisible' : ''}
        onClick={() => onOpen({ kind: first ? 'connect' : 'create' })}
      >
        <Plus size={15} />
        {t(first ? 'memory.init' : 'memory.new')}
      </Button>
    </>
  );
}
