import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ChevronDown } from 'lucide-react';

// The height of the cue, which lies over the end of the list.
const CUE = 34;

/** The cue over the end of something that scrolls. Its parent is `relative`. */
export function MoreBelow({ text, onClick }: { text: string; onClick: () => void }) {
  return (
    <button
      type="button"
      // The keyboard already scrolls the list by moving through its rows.
      tabIndex={-1}
      className="absolute inset-x-0 -bottom-px z-[5] flex cursor-pointer items-center justify-center gap-1.5 bg-sunken text-[12.5px] font-semibold text-ink-2 [border-top:var(--sep)] hover:text-ink"
      // One more pixel, past the clipped edge: a list of fractional height would show a sliver of a row.
      style={{ height: CUE + 1 }}
      onMouseDown={(e) => e.preventDefault()}
      onClick={onClick}
    >
      {text}
      <ChevronDown size={14} aria-hidden="true" />
    </button>
  );
}

/** A list that scrolls when its parent runs out of height, and says how many rows are still below. */
export default function ScrollList({
  more,
  className = 'ss-list !shadow-none',
  children,
}: {
  /** The words for this many rows below. */
  more: (count: number) => string;
  /** Its frame; empty for a list that has one around it already. */
  className?: string;
  /** One element per row. */
  children: ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const [below, setBelow] = useState(0);
  const measure = () => {
    const el = ref.current;
    const rows = el?.firstElementChild;
    if (!el || !rows) return;
    if (el.scrollHeight - el.scrollTop - el.clientHeight <= 4) return setBelow(0);
    const end = el.getBoundingClientRect().bottom - CUE;
    // A row that only loses its padding to the cue still reads as shown.
    setBelow([...rows.children].filter((r) => r.getBoundingClientRect().bottom - end > 12).length);
  };
  useEffect(() => {
    const el = ref.current;
    if (!el?.firstElementChild || typeof ResizeObserver === 'undefined') return;
    // The list's own height follows the window; the rows' follows their number and text.
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    ro.observe(el.firstElementChild);
    return () => ro.disconnect();
  }, []);
  return (
    <div className={`relative flex min-h-0 flex-col ${className}`}>
      <div
        ref={ref}
        className="min-h-0 overflow-y-auto"
        // Tabbing to a row's checkbox, half a row above its end, brings the row out from under the cue.
        style={{ scrollPaddingBottom: CUE + 28 }}
        onScroll={measure}
      >
        <div>{children}</div>
      </div>
      {below > 0 && (
        <MoreBelow
          text={more(below)}
          onClick={() => ref.current?.scrollTo({ top: ref.current.scrollHeight })}
        />
      )}
    </div>
  );
}
