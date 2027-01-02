import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import CopyButton from '../CopyButton';
import FileChange from '../FileChange';
import ProblemDialog from '../ProblemDialog';
import Spinner from '../Spinner';
import { targetNames } from '../instructions/instructionsView';
import type { GuidanceFile } from './guidanceFiles';
import { guidanceErrorMessage, guidanceFailures } from './memoryView';

const KNOWN = ['modified', 'malformed', 'unreadable', 'unsupported'];

/** Says what is wrong with guidance skillshare leaves alone, and how to set it right. An edited one
 *  can go back to the standard text here; the rest is done by hand. */
export default function BrokenGuidanceDialog({
  file,
  onClose,
}: {
  file: GuidanceFile;
  onClose: () => void;
}) {
  const t = useT();
  const client = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState('');
  const detail = file.detail ?? '';
  const known = KNOWN.includes(detail);
  const edited = detail === 'modified';
  const targets = file.targets.join(t('instructions.shared.listSep'));
  const values = { file: fileName(file.file) || targets };
  const request = { targets: [], modes: {}, remove: [], reset: file.targets };
  const plan = useQuery({
    queryKey: queryKeys.memory.guidancePlan(request),
    queryFn: ({ signal }) => api.planMemoryGuidance(request, signal),
    enabled: edited,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  const changes = plan.data?.changes ?? [];
  const warnings = plan.data?.warnings ?? [];
  const others = [
    ...new Set(warnings.flatMap((w) => (w.code === 'also_read_by' ? (w.targets ?? []) : []))),
  ];
  const reset = async () => {
    if (!plan.data || busy) return;
    setBusy(true);
    setFailed('');
    try {
      const result = await api.applyMemoryGuidance(request, plan.data.token);
      if (result.success) onClose();
      else setFailed(guidanceFailures(result.errors, t));
    } catch (err) {
      setFailed(guidanceErrorMessage(err, t));
    } finally {
      // Also after a refusal: the preview has to show the file as it is now.
      void invalidate(client, 'managedFilesChanged');
      setBusy(false);
    }
  };
  return (
    <ProblemDialog
      title={t('memory.broken.title', { targets })}
      problem={t(`memory.connectionDetail.${detail}`, undefined, detail)}
      reason={t(`memory.broken.${known ? detail : 'unreadable'}.why`, values)}
      confirmText={edited ? t('memory.broken.modified.reset') : undefined}
      onConfirm={() => void reset()}
      onClose={onClose}
      busy={busy}
      disabled={plan.isFetching || !!plan.error || changes.length === 0}
      extra={
        file.file && (
          <CopyButton
            value={file.file}
            title={t('common.copyPath')}
            label={t('common.copyPath')}
            copiedLabel={t('memory.copied')}
            errorMessage={t('memory.copyFailed')}
            unstyled
            animateWidth
            className="ss-btn ghost sm"
          />
        )
      }
    >
      <div className="flex flex-col gap-1">
        <h3 className="text-[13px] font-semibold">{t('problem.how')}</h3>
        <p className="text-[13.5px] leading-relaxed text-ink-2">
          {t(`memory.broken.${known ? detail : 'unreadable'}.how`, values)}
        </p>
        {file.file && !edited && (
          <p
            dir="ltr"
            className="font-mono text-[12px] text-ink-3 [overflow-wrap:anywhere] rtl:text-right"
          >
            {file.file}
          </p>
        )}
      </div>
      {edited && (
        <div className="flex flex-col gap-2">
          {plan.isPending && <Spinner className="self-center" />}
          {changes.map(({ path, before, after }) => (
            <FileChange
              key={path}
              path={path}
              before={before}
              after={after}
              note={t('problem.after')}
            />
          ))}
          {others.length > 0 && (
            <p className="text-[12.5px] text-ink-3">
              {t('memory.alsoReadBy', { targets: targetNames(others, t) })}
            </p>
          )}
          {warnings
            .filter(({ code }) => code === 'over_limit')
            .map(({ target = '', limit = 0, chars = 0 }) => (
              <div key={target} className="ss-note warn">
                {t('memory.overLimit', { target, limit, chars })}
              </div>
            ))}
          {/* Someone set it right, or changed it again, since the page was read. */}
          {changes.length === 0 &&
            [...new Set(plan.data?.skipped.map(({ reason }) => reason))].map((reason) => (
              <div key={reason} className="ss-note">
                {t(
                  `memory.connectionDetail.${reason}`,
                  undefined,
                  t(`memory.connection.${reason}`, undefined, reason),
                )}
              </div>
            ))}
          {(failed || plan.error) && (
            <div role="alert" className="ss-note bad whitespace-pre-wrap">
              {failed || guidanceErrorMessage(plan.error, t)}
            </div>
          )}
        </div>
      )}
    </ProblemDialog>
  );
}
