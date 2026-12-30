import type { CSSProperties, ReactNode } from 'react';
import { Bot, Check, CircleAlert, Download, FolderDown, GitBranch, Puzzle, X } from 'lucide-react';
import Button from './Button';
import ProgressBar from './ProgressBar';
import { parseRemoteURL } from '../lib/parseRemoteURL';
import { useT } from '../i18n';
import type { ConfigEntry } from '../api/client';
import { useInstallFromConfig } from '../hooks/useInstallFromConfig';

/** Rows finish one after another, so results read top to bottom. */
const stagger = (i: number): CSSProperties => ({
  animationDelay: `${i * 50}ms`,
  animationFillMode: 'both',
});

/** Install dialog section: what config records of this kind but the disk lacks, installed in one go. */
export default function ConfigInstallPanel({ kind }: { kind: ConfigEntry['kind'] }) {
  return <MissingEntries kind={kind} state={useInstallFromConfig(kind)} compact />;
}

/** The entries as a list under one title and button. `compact` is the dialog's: the list scrolls and a finished run waits for Done. */
export function MissingEntries({
  kind,
  state,
  compact = false,
}: {
  kind: ConfigEntry['kind'];
  state: ReturnType<typeof useInstallFromConfig>;
  compact?: boolean;
}) {
  const t = useT();
  const {
    entries,
    file,
    phase,
    done,
    failed,
    reasons,
    warnings,
    summary,
    contents,
    error,
    run,
    dismiss,
  } = state;
  if (entries.length === 0) return null;

  const bad = failed.size > 0;
  const recoveries = entries.filter((entry) => entry.missingGit).length;
  const project = file === '.skillshare/config.yaml';
  const restoreOnly = recoveries === entries.length && !project;
  let actionLabel = t('install.fromConfig.install');
  let icon = <FolderDown size={16} className="text-ink-2" />;
  let title = t('install.fromConfig.title', { items: contents });
  let note = t('install.fromConfig.hint', { file });
  if (recoveries) {
    title = t('install.fromConfig.pending', { items: contents });
    note = t('install.fromConfig.restoreHint');
    if (project) note += ' ' + t('install.fromConfig.projectHint');
    actionLabel = restoreOnly
      ? t('install.fromConfig.restore')
      : t('install.fromConfig.installRestore');
  }
  if (phase === 'running') {
    icon = <Download size={16} className="text-ink-2" />;
    title = restoreOnly
      ? t('install.fromConfig.restoring')
      : t('install.fromConfig.installing', { file });
    note = t('install.audited');
  } else if (done) {
    icon = bad ? (
      <CircleAlert size={16} className="ss-pop text-bad" />
    ) : (
      <Check size={16} strokeWidth={2.6} className="ss-pop text-ok" />
    );
    title = summary;
    note = bad || state.restoredOnly ? '' : t('install.fromConfig.syncHint', { file });
  }
  const problems = [done && bad ? reasons : error, done && warnings].filter(Boolean).join('\n');

  let action: ReactNode = null;
  if (phase === 'idle' || (done && bad)) {
    action = (
      <Button variant={compact && !done ? 'primary' : 'secondary'} size="sm" onClick={run}>
        <Download size={14} />
        {done ? t('install.preview.retry') : actionLabel}
      </Button>
    );
  } else if (done && compact) {
    action = (
      <Button variant="secondary" size="sm" onClick={dismiss}>
        {t('install.done')}
      </Button>
    );
  }

  return (
    <div className={`ss-collapse ${phase === 'closing' ? 'shut' : ''}`}>
      {/* Collapsing clips; at rest that would cut the list's shadow in Playful. */}
      <section
        className={`flex min-w-0 flex-col gap-2 ${phase === 'closing' ? '' : 'overflow-visible'}`}
        aria-live="polite"
      >
        <div className="flex flex-wrap items-start gap-x-3 gap-y-2 sm:flex-nowrap">
          <div
            key={phase}
            className="flex min-w-0 flex-1 basis-full items-start gap-2 animate-fade-in sm:basis-0"
          >
            <span className="mt-0.5 shrink-0">{icon}</span>
            <div className="min-w-0">
              <h2
                className={`m-0 text-[13px] font-semibold text-ink ${phase === 'running' ? 'ss-shimmer' : ''}`}
              >
                {title}
              </h2>
              {note && <p className="m-0 text-[13px] text-ink-2">{note}</p>}
              {problems && (
                <p className="m-0 text-[13px] text-bad whitespace-pre-line break-words">
                  {problems}
                </p>
              )}
            </div>
          </div>
          {action}
        </div>
        <ProgressBar active={phase === 'running'} label={title} className="[--bar-gap:8px]" />
        <div className={`ss-list ${compact ? '!shadow-none' : ''}`}>
          <div className={compact ? 'max-h-[164px] overflow-y-auto' : ''}>
            {entries.map((e, i) => {
              const lost = done && failed.has(e.name);
              const row = phase === 'running' ? 'updating' : done && !lost ? 'flash' : '';
              return (
                <div
                  key={e.name}
                  className={`ss-r relative !min-h-10 ${row}`}
                  style={done ? stagger(i) : undefined}
                >
                  {e.tracked ? (
                    <span className="w-[26px] grid place-items-center text-ink-2">
                      <GitBranch size={15} />
                    </span>
                  ) : (
                    <span className={`ss-cat sm ${kind}`}>
                      {kind === 'agent' ? <Bot size={13} /> : <Puzzle size={13} />}
                    </span>
                  )}
                  <span className="nm m truncate shrink-0 max-w-[55%]">{e.name}</span>
                  {e.tracked && (
                    <span className="ss-tag">
                      {e.missingGit && (!done || lost)
                        ? t('install.fromConfig.missingGit')
                        : 'tracked'}
                    </span>
                  )}
                  <span className="min-w-0 flex-1 truncate font-mono text-xs text-ink-3">
                    {parseRemoteURL(e.source)?.ownerRepo ?? e.source}
                  </span>
                  <span className="w-5 grid place-items-center">
                    {done &&
                      (lost ? (
                        <X
                          size={15}
                          strokeWidth={2.6}
                          className="ss-pop text-bad"
                          style={stagger(i)}
                        />
                      ) : (
                        <Check
                          size={15}
                          strokeWidth={2.6}
                          className="ss-pop text-ok"
                          style={stagger(i)}
                        />
                      ))}
                  </span>
                </div>
              );
            })}
          </div>
        </div>
      </section>
    </div>
  );
}
