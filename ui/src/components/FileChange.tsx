import { Fragment, useLayoutEffect, useMemo, useRef } from 'react';
import type { ReactNode } from 'react';
import { shortenHome } from '../lib/paths';
import { gitDiff } from './instructions/instructionsView';

export interface FileChangeProps {
  path: string;
  before: string;
  after: string;
  /** Said beside the path, such as what the view shows. */
  note?: ReactNode;
  /** A line to point at, counted from 1, in a file shown as it is (`before` equal to `after`). */
  mark?: number;
}

// Lines above the first change that stay in view, and a pane's sticky header.
const LEAD = 110;

function Lines({ before, after, mark }: Pick<FileChangeProps, 'before' | 'after' | 'mark'>) {
  const ref = useRef<HTMLDivElement>(null);
  const lines = useMemo(() => gitDiff(before, after), [before, after]);
  // A change far down a long file would sit out of sight. On a phone the whole dialog scrolls,
  // and that is left alone.
  useLayoutEffect(() => {
    const box = ref.current?.closest('.ss-pair > .r, [data-scroll]');
    const changed = [...(ref.current?.querySelectorAll('.add, .del, [data-mark]') ?? [])];
    // The marker above a block changes with every edit; what the reader looks for is in the block.
    const line = changed.find((el) => !el.textContent?.includes('<!-- skillshare:')) ?? changed[0];
    if (!box || !line || box.querySelector('.ss-diff') !== ref.current) return;
    const top = line.getBoundingClientRect().top - box.getBoundingClientRect().top;
    box.scrollTop = Math.max(0, box.scrollTop + top - LEAD);
  }, [before, after, mark]);
  return (
    <div ref={ref} className="ss-diff" dir="auto">
      {lines.map((l, i) => (
        <div
          key={i}
          className={l.kind === 'same' ? (i + 1 === mark ? 'bg-warn-bg' : undefined) : l.kind}
          data-mark={i + 1 === mark ? '' : undefined}
        >
          <span aria-hidden="true">{l.kind === 'add' ? '+' : l.kind === 'del' ? '−' : ''}</span>
          <span>{l.text || ' '}</span>
        </div>
      ))}
    </div>
  );
}

/** A file and what changes in it, for the right side of a SplitDialog. */
export function FilePane({ path, before, after, note, mark }: FileChangeProps) {
  return (
    <>
      <div className="sticky top-0 z-1 flex flex-wrap items-center gap-2 bg-sunken px-[18px] py-[11px] [border-bottom:var(--sep)]">
        <b
          dir="ltr"
          className="min-w-0 flex-[1_1_160px] font-mono text-[12.5px] [overflow-wrap:anywhere] rtl:text-right"
        >
          {/* Short of room, it breaks between folders, not inside the file's name. */}
          {shortenHome(path)
            .split('/')
            .map((part, i) => (
              <Fragment key={i}>
                {i > 0 && (
                  <>
                    /<wbr />
                  </>
                )}
                {part}
              </Fragment>
            ))}
        </b>
        {note && <span className="text-[12px] text-ink-3">{note}</span>}
      </div>
      <Lines before={before} after={after} mark={mark} />
    </>
  );
}

/** The same in a box, for a dialog of one column. */
export default function FileChange({ path, before, after, note }: FileChangeProps) {
  return (
    <div className="ss-list !shadow-none">
      <div className="ss-lh !normal-case">
        <span
          dir="ltr"
          className="min-w-0 flex-1 truncate font-mono text-[12.5px] font-semibold text-ink rtl:text-right"
          title={path}
        >
          {shortenHome(path)}
        </span>
        {note && <span className="shrink-0">{note}</span>}
      </div>
      <div data-scroll="" className="max-h-[230px] overflow-y-auto">
        <Lines before={before} after={after} />
      </div>
    </div>
  );
}
