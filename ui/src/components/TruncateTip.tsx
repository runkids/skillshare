import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { isLocalPath } from '../i18n';

const DELAY = 300;
// From the cursor, as Tooltip's followCursor places its tip.
const OFFSET = 12;
const MARGIN = 8;

/**
 * Shows the full text of a cut-off `.truncate` or `.ss-desc` element on hover, app-wide, so call sites don't opt in.
 * A `title` on one is shown here too, in place of the browser's own tooltip, which on a dark page is
 * hard to tell from the page; it shows only when the line does not already show all of it.
 * It sits by the cursor and follows it, like the browser's own.
 */
export default function TruncateTip() {
  const [tip, setTip] = useState<{
    text: string;
    mono: boolean;
    dir: string;
    x: number;
    y: number;
  } | null>(null);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let current: Element | null = null;
    // The title taken off `current` so the browser does not show its own tooltip as well.
    let title: string | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let frame: number | undefined;
    let shown = false;
    const cursor = { x: 0, y: 0 };
    // A click or scroll closes the tip but keeps the title off, so the browser's own does not appear instead.
    const dismiss = () => {
      clearTimeout(timer);
      if (frame !== undefined) cancelAnimationFrame(frame);
      frame = undefined;
      shown = false;
      setTip(null);
    };
    const hide = () => {
      dismiss();
      // Not when React has set a new title meanwhile.
      if (current && title != null && !current.hasAttribute('title')) {
        current.setAttribute('title', title);
      }
      current = null;
      title = null;
    };
    const over = (e: MouseEvent) => {
      cursor.x = e.clientX;
      cursor.y = e.clientY;
      const found = e.target instanceof Element ? e.target.closest('.truncate, .ss-desc') : null;
      // A Tooltip around the text already explains it.
      const el = found?.closest('[data-tip]') ? null : found;
      if (el === current) return;
      hide();
      if (!el) return;
      current = el;
      const text = el.textContent ?? '';
      title = el.getAttribute('title');
      if (title != null) el.removeAttribute('title');
      const cut = el.scrollWidth > el.clientWidth;
      const full = title || text;
      if (!cut && (!title || text.includes(title))) return;
      // A path reads from left to right, also as the title of a line that runs the other way.
      const { fontFamily, direction: dir } = getComputedStyle(el);
      const mono = /mono|menlo|consolas|courier/i.test(fontFamily);
      timer = setTimeout(() => {
        shown = true;
        setTip({ text: full, mono, dir: isLocalPath(full) ? 'ltr' : dir, ...cursor });
      }, DELAY);
    };
    const move = (e: MouseEvent) => {
      cursor.x = e.clientX;
      cursor.y = e.clientY;
      if (!shown || frame !== undefined) return;
      frame = requestAnimationFrame(() => {
        frame = undefined;
        setTip((t) => t && { ...t, ...cursor });
      });
    };
    const out = (e: MouseEvent) => {
      if (!e.relatedTarget) hide();
    };
    document.addEventListener('mouseover', over);
    document.addEventListener('mousemove', move);
    document.addEventListener('mouseout', out);
    document.addEventListener('mousedown', dismiss);
    window.addEventListener('scroll', dismiss, true);
    return () => {
      clearTimeout(timer);
      if (frame !== undefined) cancelAnimationFrame(frame);
      document.removeEventListener('mouseover', over);
      document.removeEventListener('mousemove', move);
      document.removeEventListener('mouseout', out);
      document.removeEventListener('mousedown', dismiss);
      window.removeEventListener('scroll', dismiss, true);
    };
  }, []);

  // Render hidden, measure, then place below the cursor (above when it would leave the viewport).
  useLayoutEffect(() => {
    const node = ref.current;
    if (!node || !tip) return;
    const below = tip.y + OFFSET;
    node.style.left = `${Math.max(MARGIN, Math.min(tip.x + OFFSET, window.innerWidth - node.offsetWidth - MARGIN))}px`;
    node.style.top = `${below + node.offsetHeight > window.innerHeight - MARGIN ? Math.max(MARGIN, tip.y - OFFSET - node.offsetHeight) : below}px`;
    node.style.visibility = 'visible';
  }, [tip]);

  if (!tip) return null;
  return createPortal(
    <div
      ref={ref}
      role="tooltip"
      dir={tip.dir}
      // Wide enough for a long command. A command or path keeps its monospace, and may break anywhere:
      // it has few spaces to wrap at.
      className={`ss-tip pointer-events-none fixed z-[9999] max-w-[min(40rem,calc(100vw-16px))] animate-fade-in ${tip.mono ? 'break-all font-mono' : 'break-words'}`}
      style={{ left: 0, top: 0, visibility: 'hidden' }}
    >
      {/* Cut short inside the padding: the tip cannot scroll, so past a few lines the rest would only
          run off the screen. A title can list several commands, one per line. */}
      <span className="line-clamp-[14] whitespace-pre-line">{tip.text}</span>
    </div>,
    document.body,
  );
}
