import { HOLDS_OWN_FILES } from '../sync/syncView';

/** How an extra stands in one target: the tone and words for each status the server sends. */
export const EXTRA_STATUS: Record<string, { tone: string; labelKey: string }> = {
  synced: { tone: 'ok', labelKey: 'extras.status.synced' },
  drift: { tone: 'warn', labelKey: 'extras.status.drift' },
  modified: { tone: 'warn', labelKey: 'extras.status.modified' },
  'not synced': { tone: 'warn', labelKey: 'extras.status.notSynced' },
  'no source': { tone: 'bad', labelKey: 'extras.status.sourceMissing' },
  [HOLDS_OWN_FILES]: { tone: 'warn', labelKey: 'extras.status.holdsOwnFiles' },
};
