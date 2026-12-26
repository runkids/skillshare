import { useEffect, useState } from 'react';

const SETTLE_MS = 180;

/** `value` once it stops changing, for a request that should not go out on every key press. `initial` until then. */
export function useSettled<T>(value: T, initial: T = value): T {
  const [settled, setSettled] = useState(initial);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), SETTLE_MS);
    return () => clearTimeout(timer);
  }, [value]);
  return settled;
}
