import { targetDisplay } from '../../lib/targetDisplay';
import { Folder, Globe } from 'lucide-react';
import AgentStack from '../AgentStack';
import Tooltip from '../Tooltip';
import { plural, useT } from '../../i18n';
import { splitTargets } from '../../lib/resourceGrouping';

/** Projects a tooltip names before it only counts the rest. */
const LISTED = 6;

/**
 * Where a change goes: global targets as logos, then project targets in one folder pill that draws
 * each tool once however many projects get it, with the count when there is more than one.
 * Hovering either side names the targets it stands for.
 */
export default function SyncTargets({ targets, max = 5 }: { targets: string[]; max?: number }) {
  const t = useT();
  const { global, projects } = splitTargets(targets);
  const tools = [...new Set(projects.flatMap(([, list]) => list))];
  const rest = projects.length - LISTED;
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5">
      {global.length > 0 && (
        <Tooltip
          content={
            <span className="flex flex-col gap-0.5">
              <span className="flex items-center gap-1.5 font-semibold">
                <Globe size={12} aria-hidden="true" />
                {t('resources.targets.global')}
              </span>
              <span className="opacity-70">{global.map(targetDisplay).join(', ')}</span>
            </span>
          }
        >
          <AgentStack
            targets={global}
            max={max}
            showRest
            iconSize={14}
            className="rounded-full hover:shadow-[0_0_0_3px_var(--line-soft)]"
          />
        </Tooltip>
      )}
      {projects.length > 0 && (
        <Tooltip
          content={
            projects.length === 1 ? (
              <span className="flex flex-col gap-0.5">
                <span className="font-semibold">
                  {t('app.project')} <span className="font-mono">{projects[0][0]}</span>
                </span>
                <span className="opacity-70">{projects[0][1].map(targetDisplay).join(', ')}</span>
              </span>
            ) : (
              <span className="flex min-w-[200px] flex-col gap-1">
                <span className="font-semibold">
                  {t(plural('sync.projects', projects.length), { count: projects.length })}
                </span>
                {projects.slice(0, LISTED).map(([name, list]) => (
                  <span key={name} className="flex justify-between gap-4">
                    <span className="flex items-center gap-1.5">
                      <Folder size={12} aria-hidden="true" className="opacity-70" />
                      <span className="font-mono">{name}</span>
                    </span>
                    <span className="opacity-70">{list.map(targetDisplay).join(', ')}</span>
                  </span>
                ))}
                {rest > 0 && (
                  <span className="opacity-70">
                    {t(plural('sync.moreProjects', rest), { count: rest })}
                  </span>
                )}
              </span>
            )
          }
        >
          <span
            className="ss-pj logos"
            role="img"
            aria-label={`${t('app.project')}: ${projects
              .slice(0, LISTED)
              .map(([name]) => name)
              .join(', ')}${rest > 0 ? ` +${rest}` : ''}`}
          >
            <Folder size={12} aria-hidden="true" />
            {projects.length > 1 && projects.length}
            <AgentStack targets={tools} max={max} showRest iconSize={14} />
          </span>
        </Tooltip>
      )}
    </span>
  );
}
