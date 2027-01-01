import { useEffect, useRef } from 'react';
import type { ReactNode } from 'react';
import { ChevronDown } from 'lucide-react';
import { useT } from '../i18n';
import AgentStack from './AgentStack';

/**
 * The one line that a rarely changed part of a page comes down to: whose it is, how it stands, and a
 * way into the details. First row of an `.ss-list`; a press anywhere but on `action` opens them.
 */
export default function DetailsLine({
  open,
  onToggle,
  ready = true,
  targets,
  title,
  status,
  action,
}: {
  open: boolean;
  onToggle: () => void;
  /** Until then the line is empty and only keeps its place. */
  ready?: boolean;
  targets: string[];
  title: string;
  status?: { tone: 'ok' | 'warn'; text: string };
  action?: ReactNode;
}) {
  const t = useT();
  const line = useRef<HTMLDivElement>(null);
  // From here on a logo that joins the stack grows in. The first ones are just there.
  useEffect(() => {
    if (ready) line.current!.dataset.live = '';
  }, [ready]);
  return (
    <div ref={line} className="ss-r ss-dl link flex-wrap !gap-y-2">
      {/* Its ::after covers the row. */}
      <button
        type="button"
        aria-expanded={open}
        className="flex min-h-[30px] min-w-0 flex-[1_1_300px] items-center gap-x-3 gap-y-1.5 text-start max-sm:flex-wrap after:absolute after:inset-0"
        onClick={onToggle}
      >
        {ready && (
          <>
            {targets.length > 0 && <AgentStack targets={targets} max={7} showRest />}
            {/* Short of room, the words wrap among themselves and the controls stay level. On a phone
                they get a line of their own. */}
            <span className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-0.5 max-sm:order-last max-sm:basis-full">
              <span key={title} className="ss-swap text-[14px] font-semibold">
                {title}
              </span>
              {status && (
                <span key={status.text} className={`ss-swap ss-st ${status.tone}`}>
                  {status.text}
                </span>
              )}
            </span>
          </>
        )}
        <span className="ms-auto flex shrink-0 items-center gap-1 text-[13px] font-medium text-ink-2">
          {t(open ? 'readingPath.close' : 'memory.reads.details')}
          <ChevronDown
            size={15}
            aria-hidden
            className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-180' : ''}`}
          />
        </span>
      </button>
      {action && <span className="relative flex shrink-0 gap-2">{action}</span>}
    </div>
  );
}
