import { useCallback, useEffect, useRef, useState } from 'react';
import type { ReactNode, Ref } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useT } from '../i18n';

// Its width, as in styles/choices.css.
const ARROW = 28;

const viewOf = (el?: Element | null) => el?.closest('.ss-strip > .view');

/** Scrolls the `SideScroll` around `el` until `el` is in the middle. */
export function centerInView(el?: Element | null, behavior: ScrollBehavior = 'auto') {
  const view = viewOf(el);
  if (!el || !view) return;
  const box = view.getBoundingClientRect();
  const at = el.getBoundingClientRect();
  const left = view.scrollLeft + at.left + at.width / 2 - (box.left + box.width / 2);
  // jsdom has no scrollTo.
  if (view.scrollTo) view.scrollTo({ left, behavior });
}

/** The same, but only when `el` is cut off or under an arrow: one in plain sight should not move under
 *  the pointer. `instant` is for something that is placed beside it right afterwards. */
export function uncover(el?: Element | null, behavior: ScrollBehavior = 'auto') {
  const box = viewOf(el)?.getBoundingClientRect();
  const at = el?.getBoundingClientRect();
  if (box && at && (at.left < box.left + ARROW || at.right > box.right - ARROW))
    centerInView(el, behavior);
}

/** One line that scrolls sideways when what is in it does not fit. A side with more fades out under
 *  an arrow. The one child is the row itself. */
export default function SideScroll({
  ref: outer,
  className = '',
  children,
}: {
  ref?: Ref<HTMLDivElement>;
  className?: string;
  children: ReactNode;
}) {
  const t = useT();
  const ref = useRef<HTMLDivElement>(null);
  const [more, setMore] = useState({ left: false, right: false });
  const measure = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    const max = el.scrollWidth - el.clientWidth;
    // Right to left, it starts at 0 on the right and counts down.
    const at = getComputedStyle(el).direction === 'rtl' ? max + el.scrollLeft : el.scrollLeft;
    const left = at > 1;
    const right = max - at > 1;
    setMore((m) => (m.left === left && m.right === right ? m : { left, right }));
  }, []);
  useEffect(() => {
    const el = ref.current;
    if (!el?.firstElementChild || typeof ResizeObserver === 'undefined') return;
    // The strip follows the window; the row in it follows what it holds.
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    ro.observe(el.firstElementChild);
    return () => ro.disconnect();
  }, [measure]);
  const go = (way: 1 | -1) => {
    const el = ref.current;
    if (el) el.scrollLeft += way * el.clientWidth * 0.7;
  };
  return (
    <div ref={outer} className={`ss-strip ${className}`}>
      <div
        ref={ref}
        className="view"
        data-left={more.left || undefined}
        data-right={more.right || undefined}
        onScroll={measure}
        // A browser leaves a half-shown item where it is. Only for the keyboard: moving one under a
        // pressed mouse would lose the click.
        onFocus={(e) => e.target.matches(':focus-visible') && centerInView(e.target)}
      >
        {children}
      </div>
      {/* The keyboard already reaches every item. */}
      <button
        type="button"
        tabIndex={-1}
        className="go left"
        data-show={more.left || undefined}
        aria-label={t('common.scrollLeft')}
        title={t('common.scrollLeft')}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => go(-1)}
      >
        <ChevronLeft size={16} aria-hidden="true" />
      </button>
      <button
        type="button"
        tabIndex={-1}
        className="go right"
        data-show={more.right || undefined}
        aria-label={t('common.scrollRight')}
        title={t('common.scrollRight')}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => go(1)}
      >
        <ChevronRight size={16} aria-hidden="true" />
      </button>
    </div>
  );
}
