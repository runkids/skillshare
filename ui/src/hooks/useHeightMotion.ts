import { useSizeMotion } from './useSizeMotion';

/**
 * Moves a box to its new height when `content` changes, instead of jumping there.
 * Reveal does it for a block that comes or goes; this is for one that stays.
 */
export function useHeightMotion<T extends HTMLElement>(content: unknown) {
  // The length of a Reveal growing open.
  return useSizeMotion<T>('height', content, 250);
}
