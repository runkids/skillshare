import type { CSSProperties } from 'react';
import AgentTile from '../AgentTile';
import { useT } from '../../i18n';
import { stackShifts } from './checkStack';

interface Props {
  /** `agents`: each Agent the check asks, true once it answered. */
  progress: { done: number; total: number; agents: Record<string, boolean> };
  label: (target: string) => string;
}

/**
 * The update check under way: the Agents it asks, then how many plugins it has answered for.
 * The text comes last so it never moves; each Agent that answers slides into a stack beside it.
 */
export default function CheckProgress({ progress, label }: Props) {
  const t = useT();
  const targets = Object.keys(progress.agents);
  const shifts = stackShifts(targets.map((target) => progress.agents[target]));
  return (
    <span className="flex items-center gap-2.5 px-3 text-[13px] whitespace-nowrap text-ink-2">
      {targets.length > 0 && (
        <span className="ss-ask">
          {targets.map((target, i) => {
            return (
              <span
                key={target}
                title={label(target)}
                data-asking={progress.agents[target] ? undefined : ''}
                style={{ '--shift': `${shifts[i]}px` } as CSSProperties}
              >
                <AgentTile target={target} size="sm" />
              </span>
            );
          })}
        </span>
      )}
      {t('plugins.checkingUpdates')}
      {progress.total > 0 && (
        <span className="tabular-nums text-ink-3">
          {t('plugins.checkedCount', { done: progress.done, total: progress.total })}
        </span>
      )}
    </span>
  );
}
