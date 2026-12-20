import { useState, type ReactNode } from 'react';
import { ChevronDown, Package } from 'lucide-react';
import AgentTile from '../AgentTile';
import Tooltip from '../Tooltip';
import { byPlugin, type PluginRun } from '../../api/plugins';
import T3Details from './T3Details';
import { useT } from '../../i18n';

/** Agents as overlapping logos. Two Agents can share a logo, so each names itself on hover or focus. */
function NamedStack({ targets, label }: { targets: string[]; label: (target: string) => string }) {
  return (
    <span className="ss-stack shrink-0">
      {targets.map((target) => (
        <Tooltip key={target} side="top" content={label(target)}>
          <AgentTile
            target={target}
            iconSize={13}
            fallback={<Package size={13} />}
            role="img"
            tabIndex={0}
            aria-label={label(target)}
          />
        </Tooltip>
      ))}
    </span>
  );
}

/** One plugin and the Agents a change or outcome applies to, with a status on the right and an optional note below. */
export function PluginRunLine({
  name,
  targets,
  label,
  right,
  note,
  frontend,
  className = '',
}: {
  name: string;
  targets: string[];
  label: (target: string) => string;
  right: ReactNode;
  note?: string;
  frontend?: PluginRun['frontend'];
  className?: string;
}) {
  return (
    <div className={`flex flex-col gap-1 ${className}`}>
      <div className="flex min-h-7 items-center gap-2">
        <span
          className="min-w-0 flex-1 truncate font-mono text-[12.5px] font-semibold"
          title={name}
        >
          {name}
        </span>
        <NamedStack targets={targets} label={label} />
        {right}
      </div>
      {frontend && <T3Details frontend={frontend} />}
      {note && <span className="break-words text-xs leading-normal text-ink-3">{note}</span>}
    </div>
  );
}

/**
 * What a run left alone, folded into one line until asked for: listed in full it buries the
 * few rows that changed. Open, it is one row per plugin, with Pi packages apart from plugins.
 * Its rows carry no logos: which Agents a plugin left alone tells nothing, and they crowd out the rows that need a look.
 * `expanded` is for when they are the whole answer: one row per Agent, with its logo, and nothing to fold.
 */
export function UnchangedRuns({
  runs,
  isPi,
  versions,
  expanded,
}: {
  runs: PluginRun[];
  isPi: (name: string) => boolean;
  versions?: boolean;
  expanded?: { label: (target: string) => string };
}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  if (runs.length === 0) return null;
  if (expanded)
    return (
      <div className="ss-list">
        {runs.map((r) => (
          <div key={`${r.name}:${r.target}`} className="ss-r min-h-10 flex-wrap py-1.5">
            <AgentTile target={r.target} />
            <span className="nm font-mono">{r.name}</span>
            <span className="text-[13px] text-ink-2">{expanded.label(r.target)}</span>
            {versions && r.version && (
              <span className="ml-auto font-mono text-xs text-ink-3">{r.version}</span>
            )}
            {r.frontend && (
              <span className="basis-full">
                <T3Details frontend={r.frontend} />
              </span>
            )}
          </div>
        ))}
      </div>
    );
  const groups = byPlugin(runs, (r) => `${r.frontend ? r.target : ''}\0${r.version ?? ''}`);
  const parts = [
    { key: 'plugins', title: t('plugins.title'), rows: groups.filter((g) => !isPi(g.name)) },
    { key: 'pi', title: t('plugins.piTitle'), rows: groups.filter((g) => isPi(g.name)) },
  ].filter((part) => part.rows.length > 0);
  return (
    <div className="flex flex-col">
      <button
        type="button"
        aria-expanded={open}
        className="flex min-h-8 items-center gap-1.5 text-left text-xs font-semibold text-ink-3"
        onClick={() => setOpen(!open)}
      >
        <span>
          {t('plugins.outcome.unchanged')} · {runs.length}
        </span>
        <ChevronDown size={14} className={`ml-auto shrink-0 ${open ? 'rotate-180' : ''}`} />
      </button>
      {open &&
        parts.map((part) => (
          <div key={part.key} className="flex flex-col pt-2">
            <div className="pb-1 text-[11px] font-semibold text-ink-3">{part.title}</div>
            {part.rows.map((g) => (
              <div
                key={`${g.name}:${g.version ?? ''}:${g.target}`}
                className="flex min-h-9 flex-wrap items-center gap-2 [border-top:var(--sep)]"
              >
                <span
                  className="min-w-0 flex-1 truncate font-mono text-[12.5px] font-semibold"
                  title={g.name}
                >
                  {g.name}
                </span>
                {versions && g.version && (
                  <span className="shrink-0 font-mono text-xs text-ink-3">{g.version}</span>
                )}
                {g.frontend && (
                  <span className="basis-full">
                    <T3Details frontend={g.frontend} />
                  </span>
                )}
              </div>
            ))}
          </div>
        ))}
    </div>
  );
}
