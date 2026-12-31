import { useCallback, useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useT } from '../i18n';
import Tabs from './Tabs';

/** One line of `TabButton`s that scrolls sideways when they do not fit. A side with more tabs fades
 *  out under an arrow, and the selected tab is brought into view. */
export default function TabStrip({
  active,
  className = '',
  children,
}: {
  /** The selected tab, to bring it into view when it changes. */
  active: string;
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
    // The strip follows the window; the row in it follows its tabs.
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    ro.observe(el.firstElementChild);
    return () => ro.disconnect();
  }, [measure]);
  const center = (tab?: Element | null) => {
    const el = ref.current;
    if (!el || !tab) return;
    const view = el.getBoundingClientRect();
    const at = tab.getBoundingClientRect();
    el.scrollLeft += at.left + at.width / 2 - (view.left + view.width / 2);
  };
  useEffect(() => center(ref.current?.querySelector('[role="tab"].on')), [active]);
  const go = (way: 1 | -1) => {
    const el = ref.current;
    if (el) el.scrollLeft += way * el.clientWidth * 0.7;
  };
  return (
    <div className={`ss-tabstrip ${className}`}>
      <div
        ref={ref}
        className="view"
        data-left={more.left || undefined}
        data-right={more.right || undefined}
        onScroll={measure}
        // A browser leaves a half-shown tab where it is. Only for the keyboard: moving a tab under a
        // pressed mouse would lose the click.
        onFocus={(e) => e.target.matches(':focus-visible') && center(e.target)}
      >
        <Tabs role="tablist">{children}</Tabs>
      </div>
      {/* The keyboard already reaches every tab. */}
      <button
        type="button"
        tabIndex={-1}
        className="go left"
        data-show={more.left || undefined}
        aria-label={t('common.tabsLeft')}
        title={t('common.tabsLeft')}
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
        aria-label={t('common.tabsRight')}
        title={t('common.tabsRight')}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => go(1)}
      >
        <ChevronRight size={16} aria-hidden="true" />
      </button>
    </div>
  );
}
