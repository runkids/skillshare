import { useEffect, useRef, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { useReturnFocus } from '../hooks/useReturnFocus';
import { dialogGhost } from '../lib/exitGhost';
import { topDialog } from '../lib/topDialog';
import FocusTrap from './FocusTrap';

// A form and its confirmation can unmount together, in either order.
let openDialogs = 0;
let previousOverflow = '';

const maxWidthClass = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-xl',
  '2xl': 'max-w-2xl',
  '3xl': 'max-w-3xl',
  '4xl': 'max-w-4xl',
  '5xl': 'max-w-5xl',
  '6xl': 'max-w-6xl',
  '7xl': 'max-w-7xl',
  full: 'max-w-none',
} as const;

const paddingClass = {
  none: '',
  sm: 'p-3',
  md: 'p-4',
  lg: 'p-6',
} as const;

interface DialogShellProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  maxWidth?: keyof typeof maxWidthClass;
  /** Use "none" with the .dh / .db / .df sections for the standard header, body and footer */
  padding?: keyof typeof paddingClass;
  /** Prevent close on Escape / backdrop click (e.g. during loading) */
  preventClose?: boolean;
  className?: string;
  ariaLabel?: string;
  /** Where the focus goes on close when what opened the dialog is gone, like a deleted row */
  focusNext?: () => HTMLElement | null;
}

export default function DialogShell({
  open,
  onClose,
  children,
  maxWidth = 'lg',
  padding = 'lg',
  preventClose = false,
  className = '',
  ariaLabel,
  focusNext,
}: DialogShellProps) {
  const trapRef = useRef<HTMLDivElement>(null);
  useReturnFocus(open, trapRef, focusNext);

  useEffect(() => {
    if (!open) return;
    const handleKey = (e: KeyboardEvent) => {
      // An inner control that used the key (an editor's completion list) keeps the dialog open.
      if (e.key !== 'Escape' || preventClose || e.defaultPrevented) return;
      // Every open dialog hears the key: only the one in front closes, so a dialog opened over
      // another does not take the one below with it.
      const top = topDialog();
      if (top && !top.contains(trapRef.current)) return;
      // The key is used: a dialog below whose listener runs later, once this one is gone, stays.
      e.preventDefault();
      onClose();
    };
    document.addEventListener('keydown', handleKey);
    return () => document.removeEventListener('keydown', handleKey);
  }, [open, preventClose, onClose, trapRef]);

  // Prevent background scroll while modal is open
  useEffect(() => {
    if (!open) return;
    if (openDialogs === 0) {
      previousOverflow = document.body.style.overflow;
      document.body.style.overflow = 'hidden';
    }
    openDialogs++;
    return () => {
      openDialogs--;
      if (openDialogs === 0) document.body.style.overflow = previousOverflow;
    };
  }, [open]);

  if (!open) return null;

  return createPortal(
    <FocusTrap inside={trapRef}>
      <div
        ref={dialogGhost}
        className="ss-scrim p-4"
        role="dialog"
        aria-modal="true"
        aria-label={ariaLabel}
        onMouseDown={(e) => {
          if (e.target !== e.currentTarget || preventClose) return;
          // The rest of the press would take the focus away from what opened the dialog.
          e.preventDefault();
          onClose();
        }}
      >
        <div
          ref={trapRef}
          className={`ss-dlg relative w-full max-h-[calc(100vh-2rem)] ${maxWidthClass[maxWidth]} ${paddingClass[padding]} animate-dialog-in ${className}`}
        >
          {children}
        </div>
      </div>
    </FocusTrap>,
    document.body,
  );
}
