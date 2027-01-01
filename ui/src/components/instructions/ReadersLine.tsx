import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { plural, useT } from '../../i18n';
import AgentStack from '../AgentStack';
import Button from '../Button';
import type { Reader } from './instructionsView';
import {
  isBehind,
  readerLabels,
  readerNames,
  readerProblem,
  readersOf,
  readerUse,
  targetNames,
} from './instructionsView';

/** Who reads a shared file, in one line. Files that need something are named under it. */
export default function ReadersLine({
  file,
  targets,
  busy,
  onPath,
  onPick,
  onSync,
  onResolve,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  busy: boolean;
  /** Draws how the targets get to the file. */
  onPath: () => void;
  /** Opens the list, or the file of one reader. */
  onPick: (key?: string) => void;
  onSync: (readers: Reader[]) => void;
  onResolve: (reader: Reader, action: 'collect' | 'reapply') => void;
}) {
  const t = useT();
  const name = file.name;
  const reads = readersOf(targets, name);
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
        <h3 className="min-w-0 flex-[1_1_220px] text-[14px] font-semibold [overflow-wrap:anywhere]">
          {reads.length > 0
            ? t(plural('instructions.reads.count', reads.length), { count: reads.length })
            : folders.length > 0
              ? t('instructions.who.folders', { names: names(folders) })
              : t('instructions.reads.none')}
        </h3>
        <span className="flex flex-wrap items-center gap-2">
          <Button variant="ghost" size="sm" onClick={onPath}>
            {t('readingPath.title')}
          </Button>
          <Button variant="secondary" size="sm" onClick={() => onPick()}>
            {t('instructions.who.open')}
          </Button>
        </span>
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
