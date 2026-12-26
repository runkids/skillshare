import type { ReactNode } from 'react';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';

/** A dialog with its choices on the left and, on the right, the file they change. */
export default function SplitDialog({
  title,
  busy = false,
  onClose,
  pane,
  footer,
  children,
}: {
  title: string;
  busy?: boolean;
  onClose: () => void;
  /** The right side. Without it the choices take the whole dialog. */
  pane?: ReactNode;
  footer: ReactNode;
  children: ReactNode;
}) {
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth="4xl"
      padding="none"
      ariaLabel={title}
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div className={`ss-pair ${pane ? '' : 'one'}`}>
        <div className="l">{children}</div>
        {pane && <div className="r">{pane}</div>}
      </div>
      <div className="df flex-wrap">{footer}</div>
    </DialogShell>
  );
}
