import { useLayoutEffect, useRef, useState } from 'react';
import { WandSparkles } from 'lucide-react';
import { useT } from '../../i18n';
import { errorLine, formatCode } from '../../lib/formatCode';
import { isLoadFailure } from '../../lib/loadFailure';
import IconButton from '../IconButton';
import { useToast } from '../Toast';

/** Lays out the code of an extension or plugin; code it cannot read stays as it is. */
export default function FormatCodeButton({
  value,
  onChange,
  disabled,
}: {
  value: string;
  onChange: (code: string) => void;
  disabled?: boolean;
}) {
  const t = useT();
  const { toast } = useToast();
  const [busy, setBusy] = useState(false);
  const now = useRef<{ value: string; onChange: (code: string) => void } | null>(null);
  useLayoutEffect(() => {
    now.current = { value, onChange };
    return () => {
      now.current = null;
    };
  });

  const run = async () => {
    setBusy(true);
    try {
      const code = await formatCode(value);
      // Typed or closed in the meantime: what is there now wins.
      if (now.current?.value !== value) return;
      if (code === value) toast(t('hooks.format.already'), 'info');
      else now.current.onChange(code);
    } catch (e) {
      const line = errorLine(e);
      if (isLoadFailure(e)) toast(t('pageError.load.text'), 'error');
      else
        toast(
          line ? t('hooks.format.syntax', { line: String(line) }) : (e as Error).message,
          'error',
        );
    } finally {
      setBusy(false);
    }
  };

  return (
    <IconButton
      size="sm"
      icon={<WandSparkles size={14} />}
      label={t('hooks.format')}
      disabled={disabled || busy || !value.trim()}
      onClick={() => void run()}
    />
  );
}
