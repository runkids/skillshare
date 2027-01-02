import type { ReactNode } from 'react';
import { pathParts, useT, withoutIsolates } from '../../i18n';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';

/** A dialog of one column that ends in a text to paste into a conversation. */
export default function PasteDialog({
  title,
  onClose,
  className,
  children,
}: {
  title: string;
  onClose: () => void;
  className?: string;
  children: ReactNode;
}) {
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="2xl"
      ariaLabel={title}
      className={className}
    >
      <DialogHeader title={title} onClose={onClose} className="!items-center !pt-3.5" />
      <div className="db !gap-5 !pt-2">{children}</div>
    </DialogShell>
  );
}

/** The text, under where it goes, with its copy button always in reach. */
export function PasteText({
  title,
  copyLabel,
  value,
  ready = true,
  fill = false,
  children,
}: {
  title: string;
  copyLabel: string;
  value: string;
  /** Off while the text is not yet the one asked for. */
  ready?: boolean;
  /** Takes the height of the side it stands in, where the text scrolls. In one column the text is
   *  shown whole and the button stays at the top of the scrolling dialog. */
  fill?: boolean;
  /** The same text in blocks that come and go by themselves, in a box that keeps its height. */
  children?: ReactNode;
}) {
  const t = useT();
  return (
    <div
      className={
        fill
          ? '@container flex min-w-0 flex-col md:min-h-0 md:flex-1'
          : '@container overflow-hidden rounded-[var(--r-inner)] border border-line'
      }
    >
      {/* In a narrow box the button stands under the title: the title keeps its line whatever the
          button says, and the text below does not move when the label changes. */}
      <div
        className={`flex items-center gap-3 border-b border-line bg-sunken @max-md:flex-col @max-md:items-start @max-md:gap-2 @max-md:!py-2.5 ${fill ? 'min-h-[46px] py-1.5 ps-5 pe-3 max-md:sticky max-md:top-0 max-md:z-[1]' : 'py-2 ps-4 pe-2'}`}
      >
        <h3 className="min-w-0 flex-1 text-[13px] font-semibold @max-md:flex-none">{title}</h3>
        <CopyButton
          value={withoutIsolates(value)}
          disabled={!ready}
          title={copyLabel}
          label={copyLabel}
          copiedLabel={t('memory.copied')}
          errorMessage={t('memory.copyFailed')}
          size={14}
          unstyled
          animateWidth
          className="ss-btn sm"
        />
      </div>
      <div
        dir="auto"
        role="region"
        tabIndex={0}
        aria-label={title}
        aria-busy={!ready}
        className={`ss-old ${fill ? 'px-5 py-4 md:min-h-0 md:flex-1 md:overflow-y-auto' : `${children ? 'h-[min(300px,26dvh)]' : 'max-h-[min(300px,26dvh)] min-h-[72px]'} overflow-y-auto px-4 py-3`} text-[13px] leading-[1.7] whitespace-pre-wrap [overflow-wrap:anywhere] focus-visible:!-outline-offset-2`}
      >
        {children ??
          pathParts(value).map((part, i) =>
            i % 2 ? (
              <bdi key={i} dir="ltr">
                {part}
              </bdi>
            ) : (
              part
            ),
          )}
      </div>
    </div>
  );
}
