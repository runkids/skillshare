import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import { instructionsErrorMessage, targetNames } from '../instructions/instructionsView';
import SyncCopiesDialog from '../instructions/SyncCopiesDialog';
import BrokenGuidanceDialog from './BrokenGuidanceDialog';
import { guidanceFiles, guidanceRows, needsFileSync } from './guidanceFiles';
import type { GuidanceFile } from './guidanceFiles';

/** Which targets are told to read these notes, one row per instruction file. */
export default function MemoryGuidance({
  onConnect,
  onTrial,
}: {
  /** Opens the settings with these targets' files picked. */
  onConnect: (preselect: string[]) => void;
  onTrial: () => void;
}) {
  const t = useT();
  // States follow files that other tabs and the CLI change, so never trust a cached copy.
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    staleTime: 0,
  });
  // Names the shared file behind a path. Not asked for without targets.
  const shared = useQuery({
    queryKey: queryKeys.instructions.shared,
    queryFn: () => api.listSharedInstructions(),
    enabled: !!data && data.targets.length > 0,
  });
  const [syncing, setSyncing] = useState<{ name: string; targets: string[] } | null>(null);
  const [broken, setBroken] = useState<GuidanceFile | null>(null);
  const rows = guidanceRows(guidanceFiles(data?.targets ?? []));
  const outdated = rows.filter((row) => row.state === 'outdated');
  const sharedName = (file: string) => shared.data?.files.find((f) => f.path === file)?.name;
  // A target that reads another's file is synced under that one's name.
  const synced = (names: string[]) => [
    ...new Set(
      names.map((name) => shared.data?.targets.find((tg) => tg.name === name)?.same_as ?? name),
    ),
  ];
  const label = (row: GuidanceFile & { files: number }) => {
    if (row.files > 1) return '';
    const name = sharedName(row.file);
    return name ? t('memory.reads.sharedFile', { name }) : fileName(row.file);
  };
  const text = (row: GuidanceFile & { files: number }) => {
    if (needsFileSync(row)) return t('memory.reads.stale');
    if (row.detail) return t(`memory.connectionDetail.${row.detail}`, undefined, row.detail);
    const key = row.files > 1 ? 'Many' : '';
    if (row.state === 'configured') return t(`memory.reads.configured${key}`, { file: label(row) });
    if (row.state === 'outdated') return t(`memory.reads.outdated${key}`, { file: label(row) });
    return t(`memory.reads.unconfigured${key}`, { file: label(row) });
  };
  const status = (row: GuidanceFile) => {
    if (needsFileSync(row)) return { tone: 'warn', label: t('extras.status.notSynced') };
    const tone = row.state === 'configured' ? 'ok' : row.state === 'unconfigured' ? 'off' : 'warn';
    return { tone, label: t(`memory.connection.${row.state}`) };
  };
  return (
    <section className="flex min-w-0 flex-col" aria-label={t('memory.reads.title')}>
      <div className="ss-sec flex-wrap">
        <h2>{t('memory.reads.title')}</h2>
        <span className="flex-1" />
        {outdated.length > 1 && (
          <Button
            variant="primary"
            size="sm"
            onClick={() => onConnect(outdated.flatMap((row) => row.targets))}
          >
            {t('memory.reads.updateAll')}
          </Button>
        )}
        <Button variant="ghost" size="sm" onClick={onTrial}>
          {t('memory.trial')}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          disabled={!data?.targets.length}
          onClick={() => onConnect([])}
        >
          {t('memory.reads.settings')}
        </Button>
      </div>
      {error ? (
        <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
      ) : (
        data &&
        (rows.length === 0 ? (
          <p className="text-[13px] text-ink-3">{t('memory.noTargets')}</p>
        ) : (
          <div className="ss-list">
            {rows.map((row) => {
              const { tone, label: state } = status(row);
              const name = sharedName(row.file);
              return (
                <div key={row.key} className="ss-r !min-h-[60px] flex-wrap !gap-y-2">
                  <AgentStack targets={row.targets} max={4} showRest />
                  <span className="flex min-w-0 flex-[1_1_220px] flex-col gap-0.5">
                    <span className="nm m truncate" title={row.targets.join(', ')}>
                      {targetNames(row.targets, t)}
                    </span>
                    <span className="text-[13px] text-ink-2">{text(row)}</span>
                  </span>
                  {row.mode && row.state !== 'broken' && (
                    <span className="ss-tag">{t(`memory.way.${row.mode}`)}</span>
                  )}
                  <span className={`ss-st ${tone}`}>{state}</span>
                  {row.state === 'unconfigured' && (
                    <Button variant="primary" size="sm" onClick={() => onConnect(row.targets)}>
                      {t('memory.reads.connect')}
                    </Button>
                  )}
                  {row.state === 'outdated' && (
                    <Button variant="primary" size="sm" onClick={() => onConnect(row.targets)}>
                      {t('memory.reads.update')}
                    </Button>
                  )}
                  {row.state === 'broken' && !needsFileSync(row) && (
                    <Button variant="secondary" size="sm" onClick={() => setBroken(row)}>
                      {t('memory.broken.open')}
                    </Button>
                  )}
                  {needsFileSync(row) && name && (
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => setSyncing({ name, targets: synced(row.targets) })}
                    >
                      {t('extras.sync')}
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
        ))
      )}
      {broken && <BrokenGuidanceDialog file={broken} onClose={() => setBroken(null)} />}
      {syncing && <SyncCopiesDialog {...syncing} onClose={() => setSyncing(null)} />}
    </section>
  );
}
