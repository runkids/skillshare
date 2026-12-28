import { useId } from 'react';
import type { ReactNode } from 'react';

export interface Option<T extends string> {
  value: T;
  label: ReactNode;
  /** What picking it does. */
  description?: ReactNode;
  /** The technical name, as a tag. */
  tag?: string;
  disabled?: boolean;
}

/** One choice out of a few, each with a line that says what it does. */
export default function OptionList<T extends string>({
  label,
  value,
  options,
  onChange,
  disabled = false,
  row = false,
}: {
  label?: string;
  value: T;
  options: Option<T>[];
  onChange: (value: T) => void;
  disabled?: boolean;
  /** Two short options, side by side. */
  row?: boolean;
}) {
  const id = useId();
  return (
    <div className="flex flex-col gap-2">
      {label && (
        <h3 id={id} className="text-[13px] font-semibold">
          {label}
        </h3>
      )}
      <div
        role="radiogroup"
        aria-labelledby={label ? id : undefined}
        className={`ss-list !shadow-none ${row ? 'grid grid-cols-2' : ''}`}
      >
        {options.map((option) => {
          const on = option.value === value;
          return (
            <button
              key={option.value}
              type="button"
              role="radio"
              aria-checked={on}
              disabled={disabled || option.disabled}
              className={`ss-r link w-full !items-start !gap-3 !py-3 text-start disabled:opacity-50 ${row ? '!bg-transparent ![border-top:0] [&+button]:![border-inline-start:var(--sep)] focus-visible:!-outline-offset-2' : ''}`}
              onClick={() => onChange(option.value)}
            >
              <span className={`ss-chk rad mt-0.5 ${on ? 'on' : ''}`} aria-hidden="true" />
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="flex flex-wrap items-center gap-2 text-[13.5px] font-semibold">
                  {option.label}
                  {option.tag && <span className="ss-tag">{option.tag}</span>}
                </span>
                {option.description && (
                  <span className="text-[12.5px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
                    {option.description}
                  </span>
                )}
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
