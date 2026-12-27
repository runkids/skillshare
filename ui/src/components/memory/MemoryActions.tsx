import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ChevronDown, Copy, FileText, FlaskConical, Plus, RefreshCw, Sparkles } from 'lucide-react';
import { api } from '../../api/client';
import { plural, useT } from '../../i18n';
import { copyText } from '../../lib/copyText';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import { SkillContextMenu } from '../TargetMenu';
import { useToast } from '../Toast';
import type { MemoryDialog } from './memoryDialog';
import { bundleUnlisted } from './memoryView';
import { useMemoryChecks } from './useMemoryChecks';

/** The page header's buttons on the Memory tab. */
export default function MemoryActions({ onOpen }: { onOpen: (dialog: MemoryDialog) => void }) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const { data } = useQuery({
    queryKey: queryKeys.memory.list,
    queryFn: () => api.listMemoryNotes(),
    staleTime: staleTimes.extras,
  });
  // Also when a starter file is gone: that is one of the things it reports.
  const checks = useMemoryChecks(!!data?.notes.length);
  const count = bundleUnlisted(checks.data ?? []).length;
  const ready = !!data?.initialized;
  const { data: guidance } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    enabled: ready,
    staleTime: staleTimes.extras,
  });
  // The one already in use here; Settings has both.
  const way = guidance?.targets.find((target) => target.mode)?.mode ?? 'passive';
  const copyGuidance = async () => {
    try {
      await copyText(data!.instructions[way]);
      toast(t('memory.guidanceCopied', { way: t(`memory.way.${way}`) }), 'success');
    } catch {
      toast(t('memory.copyFailed'), 'error');
    }
  };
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
      <Button
        variant="ghost"
        disabled={!data}
        aria-haspopup="menu"
        aria-expanded={menu !== null}
        onClick={(e) => {
          const r = e.currentTarget.getBoundingClientRect();
          setMenu({ x: r.right, y: r.bottom + 4 });
        }}
      >
        {t('memory.tools')}
        <ChevronDown size={14} />
      </Button>
      <Button variant="primary" onClick={() => onOpen({ kind: 'create' })}>
        <Plus size={15} />
        {t('memory.new')}
      </Button>
      <SkillContextMenu
        open={menu !== null}
        anchorPoint={menu ?? undefined}
        align="end"
        onClose={() => setMenu(null)}
        items={[
          ...(ready
            ? [
                {
                  key: 'brief',
                  label: t('memory.brief.title'),
                  description: t('memory.tool.brief'),
                  icon: <FileText size={15} />,
                  onSelect: () => onOpen({ kind: 'brief' }),
                },
                {
                  key: 'trial',
                  label: t('memory.trial'),
                  description: t('memory.tool.trial'),
                  icon: <FlaskConical size={15} />,
                  onSelect: () => onOpen({ kind: 'trial' }),
                },
                {
                  key: 'organize',
                  label: t('memory.tidy'),
                  description: t('memory.tool.tidy'),
                  icon: <Sparkles size={15} />,
                  onSelect: () => onOpen({ kind: 'organize' }),
                },
                {
                  key: 'copy',
                  label: t('memory.copyInstructions'),
                  description: t('memory.tool.copy'),
                  icon: <Copy size={15} />,
                  onSelect: () => void copyGuidance(),
                },
              ]
            : []),
          {
            key: 'refresh',
            label: t('memory.refresh'),
            description: t('memory.tool.refresh'),
            icon: <RefreshCw size={15} />,
            onSelect: () => void invalidate(client, 'memoryRefreshed'),
          },
        ]}
      />
    </>
  );
}
