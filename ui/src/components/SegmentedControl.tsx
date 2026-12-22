import type { ReactNode } from 'react';
import { segSlide } from '../lib/segSlide';
import { useTooltip } from '../hooks/useTooltip';

interface Option<T extends string> {
  value: T;
  label: ReactNode;
  count?: number;
  /** Tooltip; an icon-only option (its icon is aria-hidden) is also named by it. */
  title?: string;
  /** What the option does, shown while it is hovered or focused. */
  tip?: string;
  disabled?: boolean;
}

interface SegmentedControlProps<T extends string> {
  value: T;
  onChange: (value: T) => void;
  options: Option<T>[];
  size?: 'sm' | 'md';
  /** @deprecated Every segmented control now uses the connected look. */
  connected?: boolean;
  /** Custom active text colour per option (for severity tabs, etc.) */
  colorFn?: (value: T) => string | undefined;
  className?: string;
  /** Id of the visible label that names the group for screen readers. */
  labelledBy?: string;
}

export default function SegmentedControl<T extends string>({
  value,
  onChange,
  options,
  colorFn,
  className = '',
  labelledBy,
}: SegmentedControlProps<T>) {
  return (
    <div
      ref={segSlide}
      className={`ss-seg flex-wrap ${className}`}
      role={labelledBy ? 'group' : undefined}
      aria-labelledby={labelledBy}
    >
      {options.map((opt) => {
        const on = value === opt.value;
        const color = on ? colorFn?.(opt.value) : undefined;
        return (
          <Segment
            key={opt.value}
            option={opt}
            on={on}
            color={color}
            onClick={() => onChange(opt.value)}
          />
        );
      })}
    </div>
  );
}

/** One option. Its tip hangs on the button itself: `.ss-seg` and its sliding pill need each option
 *  to be a direct child, so a Tooltip wrapper cannot go around it. */
function Segment<T extends string>({
  option,
  on,
  color,
  onClick,
}: {
  option: Option<T>;
  on: boolean;
  color?: string;
  onClick: () => void;
}) {
  // Above the option and slow to come: the pointer's arrow hangs below it, and a sweep across the
  // options on the way elsewhere should not flash each one's tip.
  const { handlers, tip } = useTooltip({ content: option.tip, side: 'top', delay: 450 });
  // A disabled button gets no hover, so an option with a tip (often why it is off) stays focusable
  // and hoverable, marked disabled and ignoring clicks instead.
  const soft = option.disabled && option.tip != null;
  return (
    <>
      <button
        type="button"
        onClick={soft ? undefined : onClick}
        disabled={option.disabled && !soft}
        aria-disabled={soft || undefined}
        className={`whitespace-nowrap ${on ? 'on' : ''}`}
        style={color ? { color } : undefined}
        aria-pressed={on}
        title={option.title}
        // The tip mounts only while shown, so the button carries its text for screen readers.
        aria-description={option.tip}
        {...handlers}
      >
        {option.label}
        {option.count != null && <span className="ss-cnt">{option.count}</span>}
      </button>
      {tip}
    </>
  );
}
