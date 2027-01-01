import type { ReactNode } from 'react';
import { useSizeMotion } from '../hooks/useSizeMotion';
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
  quiet = false,
  reasonTitle,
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
  /** The confirm button as a plain one, where a solid one is too heavy. */
  quiet?: boolean;
  /** Another name for the second part, where it says what to do next and not why it matters. */
  reasonTitle?: string;
  /** The ways to fix it and the change each makes. */
  children?: ReactNode;
}) {
  const t = useT();
  // Where the button names the fix picked above it, it glides to each width. Only a quiet one is
  // measured.
  const confirmButton = useSizeMotion<HTMLButtonElement>('width', `${confirmText}\n${busy}`, 200);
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
        <Part title={reasonTitle ?? t('problem.why')}>{reason}</Part>
        {children}
      </div>
      <div className="df flex-wrap">
        {extra}
        <span className="flex-1" />
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t(confirmText ? 'common.cancel' : 'common.close')}
        </Button>
        {confirmText && (
          <Button
            ref={quiet ? confirmButton : undefined}
            variant={quiet ? 'secondary' : 'primary'}
            onClick={onConfirm}
            loading={busy}
            disabled={disabled}
          >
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
