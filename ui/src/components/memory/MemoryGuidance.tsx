import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { FlaskConical, Info } from 'lucide-react';
import { api } from '../../api/client';
import { plural, useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import DetailsLine from '../DetailsLine';
import { ReadingPathDialog } from '../ReadingPath';
import Reveal from '../Reveal';
import RevealList from '../RevealList';
import Tooltip from '../Tooltip';
import { instructionsErrorMessage, targetNames } from '../instructions/instructionsView';
import SyncCopiesDialog from '../instructions/SyncCopiesDialog';
import BrokenGuidanceDialog from './BrokenGuidanceDialog';
import { guidanceSummary, isMixed, needsFileSync } from './guidanceFiles';
import type { GuidanceFile, GuidanceRow } from './guidanceFiles';

// Inside a fold no row follows another directly, so each draws the line above itself.
const ROW = 'ss-r !min-h-[56px] flex-wrap !gap-y-2 [border-top:var(--sep)]';

/** Which targets are told to read these notes: one line, as it is rarely changed. Files that need
 *  something done show below it by themselves; everything else waits under Details. */
export default function MemoryGuidance({
  scope,
  onTry,
  onConnect,
}: {
  /** Whose notes these are. */
  scope: string;
  /** Opens the check that a new conversation can read the notes. */
  onTry: () => void;
  /** Opens the settings with these targets' files picked. */
  onConnect: (preselect: string[]) => void;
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
  const [details, setDetails] = useState(false);
  const [path, setPath] = useState(false);
  const { reading, total, attention, open, configured } = guidanceSummary(data?.targets ?? []);
  const sharedName = (file: string) => shared.data?.files.find((f) => f.path === file)?.name;
  // A target that reads another's file is synced under that one's name.
  const synced = (names: string[]) => [
    ...new Set(
      names.map((name) => shared.data?.targets.find((tg) => tg.name === name)?.same_as ?? name),
    ),
  ];
  const label = (row: GuidanceRow) => {
    if (row.files > 1) return '';
    const name = sharedName(row.file);
    return name ? t('memory.reads.sharedFile', { name }) : fileName(row.file);
  };
  const text = (row: GuidanceRow) => {
    if (needsFileSync(row)) return t('memory.reads.stale');
    if (row.detail) return t(`memory.connectionDetail.${row.detail}`, undefined, row.detail);
    const key = row.files > 1 ? 'Many' : '';
    if (row.state === 'outdated') return t(`memory.reads.outdated${key}`, { file: label(row) });
    return t(`memory.reads.unconfigured${key}`, { file: label(row) });
  };
  const headline = () => {
    if (!data) return t('memory.reads.title');
    if (total === 0) return t('memory.noTargets');
    if (reading.length === 0) return t('memory.trial.noneTitle');
    const count = reading.length;
    return count === total
      ? t(plural('memory.reads.count', count), { count })
      : t(plural('memory.reads.countOf', count), { count, total });
  };
  const status = () => {
    if (attention > 0)
      return {
        tone: 'warn' as const,
        text: t(plural('memory.reads.attention', attention), { count: attention }),
      };
    return total > 0 && open.length === 0
      ? { tone: 'ok' as const, text: t('memory.connection.configured') }
      : undefined;
  };
  const who = (row: GuidanceRow, about: string) => (
    <>
      <AgentStack targets={row.targets} max={4} showRest />
      <span className="flex min-w-0 flex-[1_1_220px] flex-col gap-0.5">
        <span className="nm m truncate" title={row.targets.join(', ')}>
          {targetNames(row.targets, t)}
        </span>
        <span className="text-[13px] text-ink-2">{about}</span>
      </span>
    </>
  );
  const openRow = (row: GuidanceRow) => {
    const name = sharedName(row.file);
    const stale = needsFileSync(row);
    return (
      <div className={ROW}>
        {who(row, text(row))}
        <span className={`ss-st ${row.state === 'unconfigured' ? 'off' : 'warn'}`}>
          {t(stale ? 'extras.status.notSynced' : `memory.connection.${row.state}`)}
        </span>
        {row.state === 'unconfigured' && (
          <Button variant="primary" size="sm" onClick={() => onConnect(row.targets)}>
            {t('memory.reads.connect')}
          </Button>
        )}
        {row.state === 'outdated' && (
          <Button variant="primary" size="sm" onClick={() => onConnect(row.targets)}>
            {t(row.files > 1 ? 'memory.reads.updateAll' : 'memory.reads.update')}
          </Button>
        )}
        {isMixed(row) && (
          <Button variant="primary" size="sm" onClick={() => onConnect(row.targets)}>
            {t('dashboard.attention.resolve')}
          </Button>
        )}
        {row.state === 'broken' && !stale && !isMixed(row) && (
          <Button variant="secondary" size="sm" onClick={() => setBroken(row)}>
            {t('memory.broken.open')}
          </Button>
        )}
        {stale && name && (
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
  };
  return (
    <>
      {error && (
        <div role="alert" className="ss-note bad">
          {instructionsErrorMessage(error, t)}
        </div>
      )}
      <section className="ss-list" aria-label={t('memory.reads.title')}>
        <DetailsLine
          open={details}
          onToggle={() => setDetails(!details)}
          ready={!!data || !!error}
          targets={reading}
          title={headline()}
          status={status()}
          action={
            <>
              <Button variant="ghost" size="sm" onClick={() => setPath(true)}>
                {t('readingPath.title')}
              </Button>
              <Button variant="secondary" size="sm" disabled={!data} onClick={() => onConnect([])}>
                {t('memory.reads.settings')}
              </Button>
            </>
          }
        />
        {data && (
          <RevealList items={open} keyOf={(row) => row.key}>
            {openRow}
          </RevealList>
        )}
        <Reveal open={details}>
          <RevealList items={configured} keyOf={(row) => row.key}>
            {(row) => (
              <div className={ROW}>
                {who(row, t(`memory.reads.way.${row.mode}`))}
                <span className="ss-st ok">{t('memory.connection.configured')}</span>
              </div>
            )}
          </RevealList>
          <div className={ROW}>
            <Info size={15} className="shrink-0 text-ink-3" aria-hidden />
            <span className="min-w-0 flex-[1_1_220px] text-[13px] text-ink-2">{scope}</span>
            <Tooltip content={t('memory.tool.trial')}>
              <Button variant="secondary" size="sm" onClick={onTry}>
                <FlaskConical size={14} />
                {t('memory.trial')}
              </Button>
            </Tooltip>
          </div>
        </Reveal>
        {broken && <BrokenGuidanceDialog file={broken} onClose={() => setBroken(null)} />}
        {path && <ReadingPathDialog page="memory" onClose={() => setPath(false)} />}
        {syncing && <SyncCopiesDialog {...syncing} onClose={() => setSyncing(null)} />}
      </section>
    </>
  );
}
