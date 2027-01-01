import type { ReactNode } from 'react';
import { usePairMotion } from '../hooks/usePairMotion';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';

/** A dialog with its choices on the left and, on the right, the file they change. */
export default function SplitDialog({
  title,
  busy = false,
  onClose,
  pane,
  bodyClassName = '',
  className = '',
  maxWidth,
  footer,
  children,
}: {
  title: string;
  busy?: boolean;
  onClose: () => void;
  /** The right side. Without it the choices take the whole dialog. */
  pane?: ReactNode;
  bodyClassName?: string;
  /** Extra classes on the dialog itself. */
  className?: string;
  /** One width with or without the pane, in place of the wider one the pane brings. */
  maxWidth?: '4xl' | '5xl' | '6xl';
  footer: ReactNode;
  children: ReactNode;
}) {
  const pair = usePairMotion();
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth={maxWidth ?? (pane ? '6xl' : '4xl')}
      padding="none"
      ariaLabel={title}
      // The pane can come and go while the dialog is open.
      className={`transition-[max-width] duration-200 ease-[cubic-bezier(0.23,1,0.32,1)] motion-reduce:transition-none ${className}`}
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div ref={pair} className={`ss-pair ${pane ? bodyClassName : 'one'}`}>
        <div className="l">{children}</div>
        {pane && <div className="r">{pane}</div>}
      </div>
      <div className="df flex-wrap">{footer}</div>
    </DialogShell>
  );
}
