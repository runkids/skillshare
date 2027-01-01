import type { MouseEvent, ReactNode } from 'react';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';

/** The text takes the focus, so the arrow and page keys scroll it. */
const focusText = (el: HTMLElement | null) => el?.focus({ preventScroll: true });

/** The same note stands behind the dialog with the same ids, and a footnote would lead there. */
function followInside(e: MouseEvent<HTMLElement>) {
  const href = (e.target as Element).closest('a')?.getAttribute('href');
  if (!href?.startsWith('#')) return;
  e.preventDefault();
  e.currentTarget.querySelector(`[id="${CSS.escape(href.slice(1))}"]`)?.scrollIntoView();
}

/** One note over most of the window, to read. A link to another note goes on inside it. */
export default function NoteReaderDialog({
  title,
  path,
  onClose,
  children,
}: {
  title: string;
  path: string;
  onClose: () => void;
  children: ReactNode;
}) {
  return (
    <DialogShell
      open
      onClose={onClose}
      maxWidth="5xl"
      padding="none"
      ariaLabel={title}
      className="h-[calc(100dvh-2rem)]"
    >
      <DialogHeader
        title={title}
        titleClassName="[overflow-wrap:anywhere]"
        subtitle={path}
        subtitleProps={{
          className: 'font-mono text-[12.5px] text-ink-3 [overflow-wrap:anywhere]',
          dir: 'ltr',
        }}
        className="sep"
        onClose={onClose}
      />
      {/* Another note starts at its top. */}
      <div
        key={path}
        ref={focusText}
        tabIndex={-1}
        role="group"
        aria-label={title}
        className="db flex-1 outline-none"
        onClick={followInside}
      >
        {children}
      </div>
    </DialogShell>
  );
}
