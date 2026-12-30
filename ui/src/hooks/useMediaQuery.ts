import { useCallback, useSyncExternalStore } from 'react';

/** Whether a CSS media query matches, kept current as the window changes. */
export function useMediaQuery(query: string) {
  const subscribe = useCallback(
    (change: () => void) => {
      const mq = window.matchMedia(query);
      mq.addEventListener('change', change);
      return () => mq.removeEventListener('change', change);
    },
    [query],
  );
  return useSyncExternalStore(subscribe, () => window.matchMedia(query).matches);
}
