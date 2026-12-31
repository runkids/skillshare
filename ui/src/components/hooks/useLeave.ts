import { useEffect, useRef, useState } from 'react';

/** Keeps what was shown for as long as its exit lasts. `out` is true while it leaves; shown again half way, the same element turns back. */
export default function useLeave<T>(value: T | null | false | undefined, ms: number) {
  const last = useRef(value);
  if (value) last.current = value;
  const on = Boolean(value);
  const [kept, setKept] = useState(on);
  if (on && !kept) setKept(true);
  useEffect(() => {
    if (on) return;
    const id = setTimeout(() => setKept(false), ms);
    return () => clearTimeout(id);
  }, [on, ms]);
  return { item: on || kept ? last.current || null : null, out: !on };
}
