import { useState } from 'react';

/**
 * Progress of a job on its status card. The fill is what is done, and the stretch it will cover next
 * breathes, so work shows even before the first item finishes. Without a `value`, or while one step is
 * the whole job, there is nothing to measure, and a runner crosses the track instead; the two never
 * share it. When the job ends the fill is given time to arrive, then the bar fades and its slot closes,
 * so it never needs unmounting.
 * `className` sets `--bar-gap` to the parent's gap, which the closed slot then takes back.
 * `working` is how many items are under way: a step that settles several at once marks them all.
 */
export default function ProgressBar({
  active,
  value,
  max = 100,
  label,
  working = 1,
  className = '',
}: {
  active: boolean;
  value?: number;
  max?: number;
  label?: string;
  working?: number;
  className?: string;
}) {
  // A new run gets a new bar, so its fill starts empty instead of sliding back from the last run.
  const [run, setRun] = useState(0);
  const [was, setWas] = useState(active);
  if (was !== active) {
    setWas(active);
    if (active) setRun(run + 1);
  }
  // What kind of bar it was is kept while it leaves; a caller often drops `value` in the same render.
  const [counted, setCounted] = useState(value !== undefined);
  if (active && counted !== (value !== undefined)) setCounted(value !== undefined);
  const oneStep = active && counted && !value && working >= max;
  const upTo = (count: number) => {
    const part = counted && max > 0 ? Math.min(Math.max(count / max, 0), 1) : 0;
    return { transform: `translateX(${(part - 1) * 100}%)` };
  };
  return (
    <span
      className={`ss-barslot ${active ? '' : 'shut'} ${className}`}
      aria-hidden={!active || undefined}
    >
      <span>
        <span
          key={run}
          className={`ss-bar ${counted && !oneStep ? '' : 'indet'} ${active ? '' : 'end'}`}
          role="progressbar"
          aria-label={label}
          aria-valuemin={0}
          aria-valuemax={max}
          aria-valuenow={counted ? value : undefined}
        >
          {counted && (
            <>
              {!oneStep && <i className="next" style={upTo((value ?? 0) + working)} />}
              <i style={upTo(value ?? 0)} />
            </>
          )}
        </span>
      </span>
    </span>
  );
}
