import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { plural, useT } from '../../i18n';
import AgentStack from '../AgentStack';
import Button from '../Button';
import type { Reader } from './instructionsView';
import {
  addableTargets,
  isBehind,
  labelNames,
  readerLabels,
  readerNames,
  readerProblem,
  readersOf,
  readerUse,
  targetNames,
} from './instructionsView';

// Names up to this many; more are a number.
const NAMED = 3;

/** Who reads a shared file, in one line. Files that need something are named under it. */
export default function ReadersLine({
  file,
  targets,
  busy,
  onPick,
  onSync,
  onResolve,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  busy: boolean;
  /** Opens the list, or the file of one reader. */
  onPick: (key?: string) => void;
  onSync: (readers: Reader[]) => void;
  onResolve: (reader: Reader, action: 'collect' | 'reapply') => void;
}) {
  const t = useT();
  const name = file.name;
  const reads = readersOf(targets, name);
  const left = addableTargets(targets, name);
  const leftCount = left.reduce((n, r) => n + 1 + r.riders.length, 0);
  const all = readerLabels(targets, file);
  const names = (rs: Reader[]) =>
    targetNames(
      rs.map((r) => readerNames(r, t)),
      t,
    );
  const folders = all.filter((r) => r.location);
  const late = all.filter((r) => isBehind(r, name));
  const edited = all.filter((r) => readerUse(r, name).status === 'modified');
  // What a sync does not solve, by what there is to say about it.
  const rest = new Map<string, Reader[]>();
  for (const r of all) {
    if (!r.trouble || late.includes(r) || edited.includes(r)) continue;
    const text = readerProblem(r, file, t);
    rest.set(text, [...(rest.get(text) ?? []), r]);
  }
  const look = (rs: Reader[]) => (
    <Button
      variant="secondary"
      size="sm"
      aria-label={`${t('instructions.who.look')}: ${names(rs)}`}
      onClick={() => onPick(rs.length === 1 ? rs[0].key : undefined)}
    >
      {t('instructions.who.look')}
    </Button>
  );

  return (
    <section className="ss-list !shrink-0" aria-label={t('instructions.detail.targets')}>
      <div className="ss-reads">
        {reads.length > 0 && (
          <AgentStack targets={reads.map((tg) => tg.name)} max={5} showRest size="md" />
        )}
        <div className="min-w-0 flex-[1_1_220px]">
          <h3 className="text-[14px] font-semibold">
            {reads.length === 0
              ? t('instructions.reads.none')
              : t(plural('instructions.reads.count', reads.length), { count: reads.length })}
          </h3>
          {folders.length > 0 && (
            <p className="mt-px text-[13px] text-ink-2 [overflow-wrap:anywhere]">
              {t('instructions.who.folders', { names: names(folders) })}
            </p>
          )}
          {reads.length > 0 && left.length > 0 && (
            <p className="mt-px text-[13px] text-ink-2">
              {left.length > NAMED
                ? t('instructions.who.more', { count: leftCount })
                : t('instructions.who.not', {
                    names: targetNames(
                      left.map((r) => labelNames([r.target, ...r.riders], t)),
                      t,
                    ),
                  })}
            </p>
          )}
        </div>
        <Button variant="secondary" size="sm" onClick={() => onPick()}>
          {t('instructions.who.open')}
        </Button>
      </div>
      {late.length > 0 && (
        <div className="ss-reads warn">
          <span className="min-w-0 flex-[1_1_220px]">
            {t('instructions.who.late', { names: names(late) })}
          </span>
          <Button variant="primary" size="sm" disabled={busy} onClick={() => onSync(late)}>
            {t('extras.sync')}
          </Button>
        </div>
      )}
      {edited.length > 0 && (
        <div className="ss-reads warn">
          <span className="min-w-0 flex-[1_1_220px]">
            {t('instructions.who.edited', { names: names(edited) })}
          </span>
          {edited.length > 1 ? (
            look(edited)
          ) : (
            <span className="flex flex-wrap gap-2">
              {(['collect', 'reapply'] as const).map((action) => (
                <Button
                  key={action}
                  variant="secondary"
                  size="sm"
                  disabled={busy}
                  onClick={() => onResolve(edited[0], action)}
                >
                  {t(`instructions.who.${action}`)}
                </Button>
              ))}
            </span>
          )}
        </div>
      )}
      {[...rest].map(([text, readers]) => (
        <div key={text} className="ss-reads warn">
          <span className="min-w-0 flex-[1_1_220px]">
            <b className="font-semibold">{names(readers)}</b> · {text}
          </span>
          {look(readers)}
        </div>
      ))}
    </section>
  );
}
