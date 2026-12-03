import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import type { AuditView } from './useInstallAuditViews';

/** An AuditView in a dialog of its own, for a page that is not the install dialog. */
export default function InstallAuditDialog({
  view,
  onClose,
  locked,
}: {
  view: AuditView;
  onClose: () => void;
  locked: boolean;
}) {
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={locked}
      ariaLabel={view.title}
      className="!max-w-[600px]"
    >
      <DialogHeader
        title={view.title}
        subtitle={view.sub ?? null}
        onClose={onClose}
        closeDisabled={locked}
      />
      <div className="db min-h-0 flex-1 overflow-y-auto">{view.body}</div>
      <div className="df">{view.foot}</div>
    </DialogShell>
  );
}
