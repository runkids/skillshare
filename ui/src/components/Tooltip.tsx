import type { ReactNode } from 'react';
import { useTooltip, type TipOptions } from '../hooks/useTooltip';

interface TooltipProps extends TipOptions {
  children: ReactNode;
  /** Display wrapper as block element */
  block?: boolean;
}

export default function Tooltip({
  children,
  content,
  side,
  followCursor,
  delay,
  block,
}: TooltipProps) {
  const { handlers, tip } = useTooltip({ content, side, followCursor, delay });
  return (
    <>
      {/* data-tip: TruncateTip leaves text inside this to this tooltip, so one hover shows one tip. */}
      <span
        className={block ? 'block' : undefined}
        data-tip={content ? '' : undefined}
        {...handlers}
      >
        {children}
      </span>
      {/* No content leaves the wrapper in place, so a caller can keep its tree stable while the text loads. */}
      {tip}
    </>
  );
}
