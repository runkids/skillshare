import { useId, type ReactNode } from 'react';
import { Check, Minus } from 'lucide-react';

interface CheckboxProps {
  label: ReactNode;
  checked: boolean;
  onChange: (checked: boolean) => void;
  className?: string;
  indeterminate?: boolean;
  disabled?: boolean;
  size?: 'sm' | 'md';
  /** Keep the label for screen readers only (row selection boxes). */
  hideLabel?: boolean;
}

export function Checkbox({
  label,
  checked,
  onChange,
  className = '',
  indeterminate = false,
  disabled = false,
  size = 'md',
  hideLabel = false,
}: CheckboxProps) {
  const id = useId();
  // On the box too, so its line is as tall as the label's.
  const text = hideLabel ? '' : size === 'sm' ? 'text-[13px]' : 'text-sm';
  // Keep the absolute, hidden input inside its label when the browser scrolls focus into view.
  return (
    <label
      htmlFor={id}
      className={`relative inline-flex ${hideLabel ? 'items-center' : 'items-start'} gap-2 select-none ${disabled ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'} ${className}`}
    >
      <input
        id={id}
        type="checkbox"
        checked={checked}
        onChange={(e) => !disabled && onChange(e.target.checked)}
        disabled={disabled}
        className="sr-only ss-chk-input"
      />
      <span className={`ss-chk ${text} ${checked || indeterminate ? 'on' : ''}`}>
        {indeterminate ? (
          <Minus size={12} strokeWidth={3} />
        ) : checked ? (
          <Check size={12} strokeWidth={3} />
        ) : null}
      </span>
      <span className={hideLabel ? 'sr-only' : `${text} text-ink`}>{label}</span>
    </label>
  );
}
