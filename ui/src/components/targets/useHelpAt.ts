import { useState } from 'react';
import type { FocusEvent } from 'react';

/** Which `data-help` part of a form has the focus: spread `watch` on the element around it. */
export function useHelpAt() {
  const [at, setAt] = useState('');
  return {
    at,
    watch: {
      onFocus: (e: FocusEvent<HTMLElement>) =>
        setAt((e.target as HTMLElement).closest<HTMLElement>('[data-help]')?.dataset.help ?? ''),
      onBlur: () => setAt(''),
    },
  };
}
