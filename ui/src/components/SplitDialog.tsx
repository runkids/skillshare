import type { ReactNode } from 'react';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';

/** A dialog with its choices on the left and, on the right, the file they change. */
export default function SplitDialog({
  title,
  busy = false,
  onClose,
  pane,
  bodyClassName = '',
  footer,
  children,
}: {
  title: string;
  busy?: boolean;
  onClose: () => void;
  /** The right side. Without it the choices take the whole dialog. */
  pane?: ReactNode;
  bodyClassName?: string;
  footer: ReactNode;
  children: ReactNode;
}) {
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth={pane ? '6xl' : '4xl'}
      padding="none"
      ariaLabel={title}
      // The pane can come and go while the dialog is open.
      className="transition-[max-width] duration-200 ease-[cubic-bezier(0.23,1,0.32,1)] motion-reduce:transition-none"
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div className={`ss-pair ${pane ? bodyClassName : 'one'}`}>
        <div className="l">{children}</div>
        {pane && <div className="r">{pane}</div>}
      </div>
      <div className="df flex-wrap">{footer}</div>
    </DialogShell>
  );
}
