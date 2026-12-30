import type { CSSProperties, ReactNode, Ref } from 'react';
import { RotateCcw } from 'lucide-react';
import { useT } from '../../i18n';

/** Numbers the styles in `styles/explain.css` place things by. */
const at = (y?: number, delay?: number) =>
  ({
    ...(y !== undefined && { '--y': `${y}px` }),
    ...(delay !== undefined && { '--d': `${delay}s` }),
  }) as CSSProperties;

export function Replay({ onClick }: { onClick: () => void }) {
  const t = useT();
  return (
    <button type="button" className="ss-ex-replay" onClick={onClick}>
      <RotateCcw size={12} />
      <span>{t('explain.replay')}</span>
    </button>
  );
}

/**
 * The frame of a picture that shows what a setting does: what there is on the left, what comes of it
 * on the right. The drawing always reads left to right, and is hidden from screen readers, so `caption`
 * says the same to them. On screen the picture speaks for itself.
 */
export function Scene({
  from,
  to,
  caption,
  box,
  onReplay,
  className = '',
  children,
}: {
  from: ReactNode;
  to: ReactNode;
  /** For screen readers only */
  caption: string;
  box: Ref<HTMLDivElement>;
  onReplay: () => void;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div ref={box} className={`ss-ex ${className}`}>
      <div className="ss-ex-h" dir="ltr">
        <div className="ss-ex-cols" aria-hidden="true">
          <span>{from}</span>
          <span className="to">{to}</span>
        </div>
        <Replay onClick={onReplay} />
      </div>
      <div className="ss-ex-b" dir="ltr" aria-hidden="true">
        {children}
      </div>
      <p className="sr-only">{caption}</p>
    </div>
  );
}

/** Something that settles in place when `on`, and fades out where it stands when not. */
export function Bit({
  on,
  from = 'left',
  delay,
  className = '',
  children,
}: {
  on: boolean;
  from?: 'left' | 'right' | 'below' | 'small' | 'still';
  delay?: number;
  className?: string;
  children?: ReactNode;
}) {
  return (
    <span
      className={`ss-ex-bit ${from} ${on ? 'on' : ''} ${className}`}
      style={at(undefined, delay)}
    >
      {children}
    </span>
  );
}

/** The room between two sides, for rails and tokens. */
export function Gap({ children }: { children?: ReactNode }) {
  return <div className="ss-ex-gap">{children}</div>;
}

/** A line that grows from the left side to the right one, `y` px down. */
export function Rail({
  on,
  y,
  delay,
  dashed,
}: {
  on: boolean;
  y: number;
  delay?: number;
  dashed?: boolean;
}) {
  return (
    <span
      className={`ss-ex-rail ${dashed ? 'dashed' : ''} ${on ? 'on' : ''}`}
      style={at(y, delay)}
    />
  );
}

/** The one thing that crosses the gap, on the curve its rail grows on. With no children it is a dot. */
export function Token({
  go,
  there,
  y,
  delay,
  back,
  children,
}: {
  go: boolean;
  /** It has crossed, so it waits unseen on the far side until the picture starts again. */
  there: boolean;
  y: number;
  delay?: number;
  /** Crosses from right to left */
  back?: boolean;
  children?: ReactNode;
}) {
  return (
    <span
      className={`ss-ex-token ${children ? '' : 'dot'} ${back ? 'back' : ''} ${go ? 'go' : there ? 'there' : ''}`}
      style={at(y, delay)}
    >
      {children}
    </span>
  );
}

/** A word on the line itself, in the middle of the gap. */
export function OnLine({ y, children }: { y: number; children: ReactNode }) {
  return (
    <span className="ss-ex-online" style={at(y)}>
      {children}
    </span>
  );
}

/** A file or folder: its name on top, what is in it below. */
export function Card({
  icon,
  name,
  end,
  className = '',
  children,
}: {
  icon: ReactNode;
  name: string;
  end?: ReactNode;
  className?: string;
  children?: ReactNode;
}) {
  return (
    <div className={`ss-ex-card ${className}`}>
      <Row icon={icon} name={name} end={end} top />
      {children}
    </div>
  );
}

export function Row({
  icon,
  name,
  end,
  top,
}: {
  icon?: ReactNode;
  name: string;
  /** Notes that take turns at the end of the row */
  end?: ReactNode;
  top?: boolean;
}) {
  return (
    <div className={`ss-ex-row ${top ? 'top' : ''}`}>
      {icon}
      <span className="n">{name}</span>
      {end && <span className="ss-ex-end">{end}</span>}
    </div>
  );
}

/** Pictures that take turns in the same place. */
export function Stack({ className = '', children }: { className?: string; children: ReactNode }) {
  return <div className={`ss-ex-stack ${className}`}>{children}</div>;
}

/** A folder whose front tips open. */
export function FolderMark({ open, size = 16 }: { open: boolean; size?: number }) {
  return (
    <svg
      className={`ss-ex-folder ${open ? 'open' : ''}`}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      <path d="M3 18V6a2 2 0 0 1 2-2h4l2.5 3H18a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
      <path d="M3 12a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
    </svg>
  );
}
