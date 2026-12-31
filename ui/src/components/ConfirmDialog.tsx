import type { MouseEvent, ReactNode } from 'react';
import Button from './Button';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { useT } from '../i18n';

interface ConfirmDialogProps {
  open: boolean;
  onConfirm: (e: MouseEvent) => void;
  onCancel: () => void;
  title: string;
  titleClassName?: string;
  subtitle?: ReactNode;
  message: ReactNode;
  confirmText?: string;
  cancelText?: string;
  variant?: 'default' | 'danger';
  loading?: boolean;
  /** The confirm button waits, such as for what the dialog shows to load. */
  disabled?: boolean;
  /** Nothing to confirm after all: only the way out is left. */
  hideConfirm?: boolean;
  wide?: boolean;
  /** A second choice shown before the confirm button. */
  extraAction?: { label: string; onClick: () => void };
  /** Where the focus goes on close when what opened the dialog is gone. */
  focusNext?: () => HTMLElement | null;
}

export default function ConfirmDialog({
  open,
  onConfirm,
  onCancel,
  title,
  titleClassName,
  subtitle,
  message,
  confirmText,
  cancelText,
  variant = 'default',
  loading = false,
  disabled = false,
  hideConfirm = false,
  wide = false,
  extraAction,
  focusNext,
}: ConfirmDialogProps) {
  const t = useT();
  const resolvedCancelText = cancelText ?? t('common.cancel');
  const resolvedConfirmText = confirmText ?? t('common.confirm');
  return (
    <DialogShell
      open={open}
      onClose={onCancel}
      maxWidth={wide ? '2xl' : 'md'}
      padding="none"
      preventClose={loading}
      ariaLabel={title}
      focusNext={focusNext}
    >
      <DialogHeader title={title} titleClassName={titleClassName} subtitle={subtitle} />
      <div className="db text-ink-2 overflow-y-auto">{message}</div>
      <div className="df">
        {resolvedCancelText && (
          <Button variant="ghost" onClick={onCancel} disabled={loading}>
            {resolvedCancelText}
          </Button>
        )}
        {extraAction && (
          <Button variant="secondary" onClick={extraAction.onClick} disabled={loading}>
            {extraAction.label}
          </Button>
        )}
        {!hideConfirm && (
          <Button
            variant={variant === 'danger' ? 'danger' : 'primary'}
            onClick={onConfirm}
            loading={loading}
            disabled={disabled}
          >
            {resolvedConfirmText}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}
