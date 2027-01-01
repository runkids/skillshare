import { useEffect, useRef } from 'react';
import type { ReactNode } from 'react';
import SideScroll, { centerInView } from './SideScroll';
import Tabs from './Tabs';

/** One line of `TabButton`s that scrolls sideways when they do not fit. The selected tab is brought
 *  into view. */
export default function TabStrip({
  active,
  className = '',
  children,
}: {
  /** The selected tab, to bring it into view when it changes. */
  active: string;
  className?: string;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => centerInView(ref.current?.querySelector('[role="tab"].on')), [active]);
  return (
    <SideScroll ref={ref} className={`ss-tabstrip ${className}`}>
      <Tabs role="tablist">{children}</Tabs>
    </SideScroll>
  );
}
