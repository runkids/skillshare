import { useState } from 'react';
import type { HandoffDraft } from './NewHandoffDialog';

// Closing the dialog keeps what was written, so leaving the tab or the page must not drop it either.
let unsaved: HandoffDraft | null = null;

/** The new handoff being written, kept until it is saved or the dashboard is reloaded. */
export function useHandoffDraft() {
  const [draft, show] = useState(unsaved);
  const setDraft = (next: HandoffDraft | null) => {
    unsaved = next;
    show(next);
  };
  return [draft, setDraft] as const;
}
