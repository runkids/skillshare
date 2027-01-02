import { useEffect, useRef, useState } from 'react';
import { Check, SquareTerminal } from 'lucide-react';
import { useT } from '../../i18n';
import { copyText } from '../../lib/copyText';
import Tooltip from '../Tooltip';
import { useToast } from '../Toast';

/** Copies the command that starts an account. The tip shows it before the click, the toast after:
 *  a touch screen has no hover. */
export default function RunCommandButton({
  command,
  className,
}: {
  command: string;
  className: string;
}) {
  const t = useT();
  const { toast } = useToast();
  const [copied, setCopied] = useState(false);
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  async function copy() {
    try {
      await copyText(command);
    } catch {
      toast(t('plugins.shareCopyFailed', { command }), 'error');
      return;
    }
    toast(t('targetDetail.runCopied', { command }), 'success');
    setCopied(true);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setCopied(false), 1500);
  }

  return (
    <Tooltip
      content={
        <>
          {t('targetDetail.runTip')}
          <span dir="ltr" className="mt-1 block break-all font-mono rtl:text-right">
            {command}
          </span>
        </>
      }
    >
      <button
        type="button"
        className={className}
        aria-label={t('targetDetail.copyRun', { command })}
        onClick={copy}
      >
        {copied ? <Check size={16} className="ss-pop text-ok" /> : <SquareTerminal size={16} />}
      </button>
    </Tooltip>
  );
}
