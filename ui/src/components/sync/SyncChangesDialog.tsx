import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { formatNumber, plural, useI18n, useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import FileDiffList from '../FileDiffList';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import { joinList } from '../targets/targetView';

export interface SyncChangesTarget {
  kind: 'skill' | 'agent' | 'extra' | 'mcp' | 'hooks';
  /** The name in the targets: a skill's folder, an agent's file, an extra's name; empty for MCP and hooks */
  name: string;
  /** An extra's file */
  file?: string;
  /** MCP: the project whose Claude Code off list this is */
  project?: string;
  title: string;
  targets: string[];
}

/** What syncing writes: each target's copy of a skill, agent or extra file against the source, or the MCP or hooks entries in one Agent file (`targets` holds its path). */
export default function SyncChangesDialog({
  open,
  onClose,
}: {
  open: SyncChangesTarget | null;
  onClose: () => void;
}) {
  return (
    <DialogShell
      open={!!open}
      onClose={onClose}
      maxWidth="3xl"
      padding="none"
      ariaLabel={open?.title ?? ''}
    >
      {open && (
        <Body
          key={[open.kind, open.name, open.file, ...open.targets].join('\n')}
          open={open}
          onClose={onClose}
        />
      )}
    </DialogShell>
  );
}

function Body({ open, onClose }: { open: SyncChangesTarget; onClose: () => void }) {
  const t = useT();
  const { locale } = useI18n();
  const [shown, setShown] = useState(0);
  const { data, error, isPending } = useQuery({
    queryKey: queryKeys.diffChanges(
      open.kind,
      open.name,
      open.file ?? open.project ?? '',
      open.targets,
    ),
    queryFn: () =>
      open.kind === 'mcp'
        ? api.mcpChanges(open.targets[0], open.project)
        : open.kind === 'hooks'
          ? api.hooksChanges(open.targets[0])
          : api.diffChanges(open.kind, open.name, open.targets, open.file),
    staleTime: 0,
    // Dropped on close, so reopening shows a spinner instead of the last diff.
    gcTime: 0,
  });
  const list = (names: string[]) => joinList(names, locale);
  const group = data?.groups[shown];
  const entries = open.kind === 'mcp' || open.kind === 'hooks';

  return (
    <>
      <DialogHeader
        className="items-center"
        title={<bdi dir="ltr">{open.title}</bdi>}
        titleClassName="font-mono break-all"
        onClose={onClose}
      >
        {group && group.files.length > 0 && (
          <span className="ml-auto shrink-0 text-[13px] text-ink-2">
            {/* MCP and hooks list entries and events, not files */}
            {t(plural(entries ? 'sync.changes' : 'update.preview.files', group.files.length), {
              count: formatNumber(group.files.length, locale),
            })}
          </span>
        )}
      </DialogHeader>
      <div className="db flex flex-col gap-3 overflow-y-auto text-ink-2">
        {isPending ? (
          <div className="flex justify-center py-6">
            <Spinner />
          </div>
        ) : error ? (
          <div className="ss-note bad">
            {t('sync.copyChanges.loadFailed', { message: (error as Error).message })}
          </div>
        ) : group ? (
          <>
            {data.groups.length > 1 && (
              <div className="flex flex-wrap items-center gap-x-3 gap-y-2 text-[13px]">
                <SegmentedControl
                  size="sm"
                  value={String(shown)}
                  onChange={(v) => setShown(Number(v))}
                  options={data.groups.map((g, i) => ({
                    value: String(i),
                    title: list(g.targets),
                    label: (
                      <span className="inline-flex items-center gap-1.5">
                        <AgentStack targets={g.targets} max={3} size="sm" />
                        {g.targets[0]}
                        {g.targets.length > 1 && ` +${g.targets.length - 1}`}
                      </span>
                    ),
                  }))}
                />
                <span className="text-ink-3">
                  {t('sync.copyChanges.differs', {
                    count: formatNumber(data.groups.length, locale),
                  })}
                </span>
              </div>
            )}
            {group.files.length === 0 && <p className="m-0">{t('update.preview.noFileChanges')}</p>}
            <FileDiffList files={group.files} />
          </>
        ) : null}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
      </div>
    </>
  );
}
