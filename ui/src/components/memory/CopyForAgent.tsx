import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import CopyButton from '../CopyButton';

/** Copies what to paste into a new conversation. It tells whichever agent gets it how to read the
 *  handoff, record that it took over and close it, so it is the same for any number of agents. */
export default function CopyForAgent({
  handoff: { id, owner = '', project },
  primary = false,
  className = '',
}: {
  handoff: MemoryHandoff;
  primary?: boolean;
  className?: string;
}) {
  const t = useT();
  const { projectRoot } = useAppContext();
  const folder = project ?? projectRoot;
  const key = folder
    ? owner
      ? 'resumeTaken'
      : 'resumeThis'
    : owner
      ? 'resumeGlobalTaken'
      : 'resumeGlobal';
  return (
    <CopyButton
      value={t(`memory.handoff.${key}`, { id, owner, project: folder ?? '' })}
      title={`${t('memory.handoff.copyForAgent')}: ${id}`}
      label={t('memory.handoff.copyForAgent')}
      copiedLabel={t('memory.handoff.copiedNow')}
      errorMessage={t('memory.copyFailed')}
      size={14}
      unstyled
      className={`ss-btn sm shrink-0 ${primary ? 'pri' : ''} ${className}`}
    />
  );
}
