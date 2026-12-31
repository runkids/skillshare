import { useState } from 'react';

/** The slide for content that changes page: forward to a deeper page, back to a shallower one, none on first show. */
export function useStepMove(depth: number) {
  const [seen, setSeen] = useState({ depth, move: '' });
  if (seen.depth !== depth) {
    setSeen({ depth, move: depth > seen.depth ? 'page-fwd' : 'page-back' });
  }
  return seen.move;
}
