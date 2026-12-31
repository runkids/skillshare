import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import CopyButton from '../CopyButton';
import { agentPrompt } from './memoryView';

/** Copies what to paste into a new conversation. It tells whichever agent gets it how to read the
 *  handoff, record that it took over and close it, so it is the same for any number of agents. */
export default function CopyForAgent({
  handoff: { id, owner = '', project, project_label: label },
  className = '',
  animateWidth = false,
}: {
  handoff: MemoryHandoff;
  className?: string;
  /** In a dialog, where the button glides to the width of its other label. */
  animateWidth?: boolean;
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
      value={agentPrompt(
        t(`memory.handoff.${key}`, {
          id,
          owner,
          project: label || '<project>',
        }),
        t,
      )}
      title={`${t('memory.handoff.copyForAgent')}: ${id}`}
      label={t('memory.handoff.copyForAgent')}
      copiedLabel={t('memory.handoff.copiedNow')}
      errorMessage={t('memory.copyFailed')}
      size={14}
      unstyled
      animateWidth={animateWidth}
      className={`ss-btn sm shrink-0 ${className}`}
    />
  );
}
