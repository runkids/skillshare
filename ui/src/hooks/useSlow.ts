import { useEffect, useState } from 'react';

/** A wait up to this many ms ends before a spinner could be more than a blink. */
export const SHORT_WAIT = 300;

/** True once `active` has lasted `ms`, so a hint appears only for a wait the user would notice. */
export function useSlow(active: boolean, ms: number) {
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    if (!active) return;
    const timer = setTimeout(() => setSlow(true), ms);
    return () => {
      clearTimeout(timer);
      setSlow(false);
    };
  }, [active, ms]);
  return active && slow;
}

/** Whether the browser believes it is online; a source on the network cannot be read otherwise. */
export function useOnline() {
  const [online, setOnline] = useState(() => navigator.onLine);
  useEffect(() => {
    const update = () => setOnline(navigator.onLine);
    window.addEventListener('online', update);
    window.addEventListener('offline', update);
    return () => {
      window.removeEventListener('online', update);
      window.removeEventListener('offline', update);
    };
  }, []);
  return online;
}
