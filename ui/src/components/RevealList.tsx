import { useState } from 'react';
import type { ReactNode } from 'react';
import { keepOrder } from '../lib/keepOrder';
import Reveal from './Reveal';

const same = (a: string[], b: string[]) =>
  a.length === b.length && a.every((key, i) => key === b[i]);

/**
 * Rows that come and go one at a time: a new one grows in, and one that is done shrinks away where it
 * was, so the rest do not jump. The rows of the first render are just there.
 */
export default function RevealList<T>({
  items,
  keyOf,
  still = false,
  className = '',
  children,
}: {
  items: readonly T[];
  keyOf: (item: T) => string;
  /** Changes land at once, such as while a search narrows the list. */
  still?: boolean;
  /** For each row's `Reveal`: `side` for labels on one line, which grow sideways. */
  className?: string;
  children: (item: T) => ReactNode;
}) {
  const byKey = new Map(items.map((item) => [keyOf(item), item]));
  const now = [...byKey.keys()];
  const [first] = useState(() => new Set(now));
  const [kept, setKept] = useState(now);
  const order = still ? now : keepOrder(kept, now);
  if (!same(order, kept)) setKept(order);
  return order.map((key) => {
    const item = byKey.get(key);
    return (
      <Reveal
        key={key}
        open={item !== undefined}
        still={still || first.has(key)}
        className={`ss-rv ${still ? '!transition-none' : ''} ${className}`}
      >
        {item !== undefined && children(item)}
      </Reveal>
    );
  });
}
