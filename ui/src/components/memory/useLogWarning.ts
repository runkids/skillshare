import type { LogFailure } from '../../api/memory';
import { useT } from '../../i18n';
import { useToast } from '../Toast';

/** Says that a change was saved while log.md could not record it. Nothing has to be undone. */
export function useLogWarning() {
  const t = useT();
  const { toast } = useToast();
  return ({ log_error: error, log_code: code }: LogFailure) => {
    // Only the system can word the other reasons, such as a missing permission.
    const reason = code ? t(`memory.log.failed.${code}`, undefined, error) : error;
    if (error) toast(t('memory.log.failed', { error: reason ?? error }), 'warning');
  };
}
