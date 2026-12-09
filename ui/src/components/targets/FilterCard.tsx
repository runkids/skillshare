import { useState } from 'react';
import type { PointerEvent, ReactNode } from 'react';
import { SlidersHorizontal } from 'lucide-react';
import type { SyncMatrixEntry } from '../../api/client';
import { plural, useT } from '../../i18n';
import Button from '../Button';
import FilterDialog from './FilterDialog';
import type { FilterFeedback } from './useFilterFeedback';

// Each side lists this many rules; the rest are counted.
const SHOWN = 3;

interface Props {
  kind: 'skill' | 'agent';
  include: string[];
  exclude: string[];
  onChange: (next: { include: string[]; exclude: string[] }) => void;
  /** Preview rows, which the count is taken from; undefined until the preview loads */
  entries: SyncMatrixEntry[] | undefined;
  /** Why the preview failed to load */
  error?: Error | null;
  /** Symlink mode links the whole folder; the rules stay, dimmed, and the preview says why. */
  symlink: boolean;
  disabled: boolean;
  feedback: FilterFeedback;
  /** A line under the head, such as other tools these rules also shape */
  note?: ReactNode;
}

/** The rules in short for the rail; they are edited in a dialog beside a preview of what they let through. */
export default function FilterCard({
  kind,
  include,
  exclude,
  onChange,
  entries,
  error,
  symlink,
  disabled,
  feedback,
  note,
}: Props) {
  const t = useT();
  const [editing, setEditing] = useState(false);
  const part = kind === 'agent' ? 'agents' : 'skills';
  const { result, setLit } = feedback;
  const said = result && [
    result.skipped > 0 &&
      t(plural('targetDetail.feedback.skipped', result.skipped), { count: result.skipped }),
    result.synced > 0 &&
      t(plural('targetDetail.feedback.synced', result.synced), { count: result.synced }),
  ];
  const resultText =
    result && (said?.filter(Boolean).join(' · ') || t(`targetDetail.feedback.none.${part}`));
  const flash = result?.shown ?? false;
  const synced = entries?.filter((e) => e.status === 'synced').length;
  const any = include.length + exclude.length > 0;
  // Touch screens send a pointer enter on tap; only a mouse hovers.
  const hover = (p: string) => (e: PointerEvent) => e.pointerType === 'mouse' && setLit(p);
  const fade = 'transition-opacity duration-150 ease-[cubic-bezier(.23,1,.32,1)] [grid-area:1/1]';

  return (
    <div className="ss-box flex flex-col gap-3.5">
      <div className="flex items-center gap-2">
        <SlidersHorizontal size={15} className="text-ink-2" />
        <b className="text-[15px]">{t('projects.filter.title')}</b>
        {/* What the last rule change did shows for a moment in place of the count. */}
        <span className="ml-auto grid min-w-0 justify-items-end text-xs">
          <span
            role="status"
            className={`truncate font-semibold text-warn ${fade} ${flash ? 'opacity-100' : 'opacity-0'}`}
          >
            {resultText}
          </span>
          {synced !== undefined && (
            <span
              className={`text-ink-3 tabular-nums ${fade} ${flash ? 'opacity-0' : 'opacity-100'}`}
            >
              {t('targetDetail.filter.count', { synced, total: entries?.length ?? 0 })}
            </span>
          )}
        </span>
      </div>
      {note}
      {any ? (
        <dl
          className={`grid grid-cols-[auto_minmax(0,1fr)] gap-x-2.5 gap-y-2.5 text-[13px] transition-opacity duration-200 ${symlink ? 'opacity-50' : ''}`}
        >
          {(['include', 'exclude'] as const).map((side) => {
            const patterns = side === 'include' ? include : exclude;
            return (
              <div key={side} className="contents">
                <dt className="font-semibold">{t(`targetDetail.${side}`)}</dt>
                <dd className="flex min-w-0 flex-col gap-1 pt-px font-mono text-xs leading-[1.45] text-ink-2">
                  {patterns.length === 0 && (
                    <span className="font-sans text-ink-3">{t('targetDetail.filter.unset')}</span>
                  )}
                  {patterns.slice(0, SHOWN).map((p) => (
                    <span
                      key={p}
                      className="truncate"
                      onPointerEnter={hover(p)}
                      onPointerLeave={() => setLit('')}
                    >
                      {p}
                    </span>
                  ))}
                  {patterns.length > SHOWN && (
                    <span className="font-sans text-ink-3">
                      {t('targetDetail.pattern.more', { count: patterns.length - SHOWN })}
                    </span>
                  )}
                </dd>
              </div>
            );
          })}
        </dl>
      ) : (
        <p className="text-[13px] leading-normal text-ink-2">
          {t(`targetDetail.filter.none.${part}`)}
        </p>
      )}
      <Button
        variant="secondary"
        className="w-full justify-center"
        onClick={() => setEditing(true)}
        disabled={disabled}
      >
        {t(any ? 'targetDetail.filter.edit' : 'targetDetail.filter.set')}
      </Button>
      {editing && (
        <FilterDialog
          kind={kind}
          include={include}
          exclude={exclude}
          onChange={onChange}
          entries={entries}
          error={error}
          symlink={symlink}
          feedback={feedback}
          onClose={() => setEditing(false)}
        />
      )}
    </div>
  );
}
