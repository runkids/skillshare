import { plural, useT } from '../../i18n';
import { relativeTo, shortenHome } from '../../lib/paths';
import type { HookTargetDef } from '../../api/hooks';
import { uniq } from '../../lib/uniq';
import AgentStack from '../AgentStack';
import AgentTile from '../AgentTile';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { targetLabel } from '../mcp/mcpView';
import {} from './hooksBoardData';
import type { ModelHook } from './hooksModel';
import { hookNote, keyLabel } from './hooksView';

/** Every target that takes hooks, with the file they go into. */
export default function HooksAgentsDialog({
  targets,
  paths,
  project,
  unsupported,
  accounts,
  hooks,
  onPick,
  onClose,
}: {
  targets: HookTargetDef[];
  paths: Record<string, string>;
  project?: string;
  /** A project's targets that take no hooks. */
  unsupported: string[];
  accounts: Record<string, string>;
  hooks: ModelHook[];
  onPick: (key: string) => void;
  onClose: () => void;
}) {
  const t = useT();
  const listed = project ? targets.filter((tg) => paths[tg.name]) : targets;
  const count = (key: string) => uniq(hooks.filter((h) => h.key === key).map((h) => h.id)).length;
  const sorted = [...listed].sort((a, b) => count(b.name) - count(a.name));
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="3xl"
      ariaLabel={t('hooks.board.allTargets')}
    >
      <DialogHeader
        title={t('hooks.board.allTargets')}
        subtitle={t(project ? 'projects.hooks.targetsInfo' : 'hooks.targetsInfo')}
        onClose={onClose}
      />
      <div className="db">
        <ul className="ss-list hw-list">
          {sorted.map((tg) => {
            const name = keyLabel(accounts, tg.name);
            const path = paths[tg.name];
            const own = count(tg.name);
            return (
              <li key={tg.name} className="hw-row">
                <div className="hw-who">
                  <AgentTile target={tg.agent ?? tg.name} />
                  <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <button
                      type="button"
                      className="min-h-6 self-start text-[13px] font-semibold hover:underline"
                      onClick={() => onPick(tg.name)}
                    >
                      {name}
                    </button>
                    {path && (
                      <code className="font-mono text-xs text-ink-3 [overflow-wrap:anywhere]">
                        {project ? relativeTo(project, path) : shortenHome(path)}
                      </code>
                    )}
                    <span className="text-xs text-ink-2">
                      {hookNote(t, tg.agent ?? tg.name, tg.note)}
                    </span>
                  </span>
                  <span className="shrink-0 text-xs text-ink-3">
                    {own
                      ? t(plural('hooks.board.hookCount', own), { count: own })
                      : t('hooks.board.noHooksYet')}
                  </span>
                  {path && (
                    <CopyButton
                      value={path}
                      title={t('hooks.copyPathOf', { name })}
                      copiedLabel={t('mcp.copied')}
                    />
                  )}
                </div>
              </li>
            );
          })}
        </ul>
        {unsupported.length > 0 && (
          <div
            className="flex items-center gap-2.5 text-[13px] text-ink-3"
            title={unsupported.map(targetLabel).join(', ')}
          >
            <AgentStack targets={unsupported} max={3} showRest className="shrink-0 opacity-55" />
            <span className="min-w-0 flex-1">
              {t(plural('projects.hooks.unsupported', unsupported.length), {
                count: unsupported.length,
              })}
            </span>
          </div>
        )}
      </div>
    </DialogShell>
  );
}
