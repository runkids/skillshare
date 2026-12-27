import type { ReactNode } from 'react';
import { useT } from '../i18n';
import Button from './Button';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';

/** Asks before a fix: what is wrong, why it matters, then what the button changes. */
export default function ProblemDialog({
  title,
  problem,
  reason,
  confirmText,
  onConfirm,
  onClose,
  extra,
  busy = false,
  disabled = false,
  children,
}: {
  title: string;
  problem: ReactNode;
  reason: ReactNode;
  /** Left out when there is nothing to do here but read. */
  confirmText?: string;
  onConfirm?: () => void;
  onClose: () => void;
  /** Another way to deal with it, at the far side of the footer. */
  extra?: ReactNode;
  busy?: boolean;
  disabled?: boolean;
  /** The ways to fix it and the change each makes. */
  children?: ReactNode;
}) {
  const t = useT();
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth="2xl"
      padding="none"
      ariaLabel={title}
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div className="db !gap-[18px]">
        <Part title={t('problem.what')}>{problem}</Part>
        <Part title={t('problem.why')}>{reason}</Part>
        {children}
      </div>
      <div className="df flex-wrap">
        {extra}
        <span className="flex-1" />
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t(confirmText ? 'common.cancel' : 'common.close')}
        </Button>
        {confirmText && (
          <Button variant="primary" onClick={onConfirm} loading={busy} disabled={disabled}>
            {confirmText}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <h3 className="text-[13px] font-semibold">{title}</h3>
      <div className="text-[13.5px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
        {children}
      </div>
    </div>
  );
}
