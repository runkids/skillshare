import { useState, useRef, useCallback, useLayoutEffect, useEffect, type ReactNode } from 'react';
import { createPortal } from 'react-dom';

const OFFSET = 12;
const MARGIN = 8;

export interface TipOptions {
  content: ReactNode;
  side?: 'top' | 'bottom';
  followCursor?: boolean;
  delay?: number;
  /** A small card for a list, in place of the dark label for a few words. */
  card?: boolean;
}

/** Tooltip's hover and focus handlers and the tip they show, for an anchor that must stay a direct
 *  child of its parent (a segmented control's option), where Tooltip's wrapper would come between.
 *  Tooltip itself is this hook on a wrapper span. */
export function useTooltip({
  content,
  side = 'bottom',
  followCursor,
  delay = 200,
  card,
}: TipOptions) {
  // `above` is where the tip's bottom edge goes above its anchor: always for side top while it fits,
  // otherwise when the tip does not fit below.
  const [pos, setPos] = useState<{ x: number; y: number; above?: number; top?: boolean } | null>(
    null,
  );
  const timerRef = useRef<ReturnType<typeof setTimeout>>(undefined);
  const visibleRef = useRef(false);
  const tooltipRef = useRef<HTMLDivElement>(null);
  const latestCursor = useRef({ x: 0, y: 0 });
  const rafRef = useRef<number | undefined>(undefined);

  // Render at (0,0) hidden → measure natural size → clamp → show
  useLayoutEffect(() => {
    const el = tooltipRef.current;
    if (!el || !pos) return;

    const w = el.offsetWidth;
    const h = el.offsetHeight;
    const vw = window.innerWidth;
    const vh = window.innerHeight;

    let x = pos.x;
    let y = pos.top && pos.above !== undefined && pos.above - h >= MARGIN ? pos.above - h : pos.y;
    if (x + w > vw - MARGIN) x = vw - MARGIN - w;
    if (x < MARGIN) x = MARGIN;
    if (y + h > vh - MARGIN) y = pos.above !== undefined ? pos.above - h : pos.y - h - OFFSET * 2;
    if (y < MARGIN) y = MARGIN;

    el.style.left = `${x}px`;
    el.style.top = `${y}px`;
    el.style.visibility = 'visible';
  }, [pos]);

  const hasContent = Boolean(content);
  const show = useCallback(
    (e: React.MouseEvent | React.FocusEvent) => {
      // Nothing to show, as on a segment without a tip.
      if (!hasContent) return;
      // Hover and focus can both start one; only the latest timer may fire.
      if (timerRef.current) clearTimeout(timerRef.current);
      if (followCursor) {
        const { clientX, clientY } = e as React.MouseEvent;
        latestCursor.current = { x: clientX + OFFSET, y: clientY + OFFSET };
        timerRef.current = setTimeout(() => {
          visibleRef.current = true;
          setPos({ ...latestCursor.current });
        }, delay);
      } else {
        const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
        timerRef.current = setTimeout(() => {
          setPos({ x: rect.left, y: rect.bottom + 4, above: rect.top - 4, top: side === 'top' });
        }, delay);
      }
    },
    [hasContent, side, followCursor, delay],
  );

  const move = useCallback((e: React.MouseEvent) => {
    latestCursor.current = { x: e.clientX + OFFSET, y: e.clientY + OFFSET };
    if (visibleRef.current && rafRef.current === undefined) {
      rafRef.current = requestAnimationFrame(() => {
        rafRef.current = undefined;
        setPos({ ...latestCursor.current });
      });
    }
  }, []);

  const hide = useCallback(() => {
    if (timerRef.current) clearTimeout(timerRef.current);
    if (rafRef.current !== undefined) cancelAnimationFrame(rafRef.current);
    rafRef.current = undefined;
    visibleRef.current = false;
    setPos(null);
  }, []);

  useEffect(
    () => () => {
      if (timerRef.current) clearTimeout(timerRef.current);
      if (rafRef.current !== undefined) cancelAnimationFrame(rafRef.current);
    },
    [],
  );

  const handlers = {
    onMouseEnter: show,
    onMouseLeave: hide,
    onMouseMove: followCursor ? move : undefined,
    // A press puts the tip away: the pointer has found what it wanted.
    onMouseDown: hide,
    // Only keyboard focus brings it up. A click focuses too, and coming back to the window focuses
    // the clicked control again; neither means the person is looking for its tip.
    onFocus: followCursor
      ? undefined
      : (e: React.FocusEvent) => {
          if ((e.target as Element).matches(':focus-visible')) show(e);
        },
    onBlur: hide,
  };
  const tip =
    pos &&
    content &&
    createPortal(
      <div
        ref={tooltipRef}
        role="tooltip"
        className={`ss-tip fixed z-[9999] whitespace-pre-line pointer-events-none animate-fade-in ${card ? 'card max-w-4xl' : 'max-w-sm'}`}
        style={{ left: 0, top: 0, visibility: 'hidden' }}
      >
        {content}
      </div>,
      document.body,
    );
  return { handlers, tip };
}
