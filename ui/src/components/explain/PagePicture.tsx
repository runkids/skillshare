import type { ReactNode, Ref } from 'react';
import { Replay } from './Explain';

/** The picture an empty page explains itself with, for the `picture` of an EmptyState. */
export default function PagePicture({
  box,
  onReplay,
  drawing = true,
  children,
}: {
  box: Ref<HTMLDivElement>;
  onReplay: () => void;
  /** Hidden from screen readers; off for one with controls in it */
  drawing?: boolean;
  children: ReactNode;
}) {
  return (
    <div ref={box} className="ss-ex-page">
      <div className="again">
        <Replay onClick={onReplay} />
      </div>
      <div className="stage" dir="ltr" aria-hidden={drawing || undefined}>
        {children}
      </div>
    </div>
  );
}
