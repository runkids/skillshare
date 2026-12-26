import { useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import CopyButton from '../CopyButton';
import ProblemDialog from '../ProblemDialog';
import type { GuidanceFile } from './guidanceFiles';
import { useReturnFocus } from './useReturnFocus';

const KNOWN = ['modified', 'malformed', 'unreadable', 'unsupported', 'mixed_modes'];

/** Says what is wrong with guidance skillshare leaves alone, and how to set it right by hand. */
export default function BrokenGuidanceDialog({
  file,
  onClose,
}: {
  file: GuidanceFile;
  onClose: () => void;
}) {
  const t = useT();
  useReturnFocus(true);
  const detail = file.detail ?? '';
  const known = KNOWN.includes(detail);
  const targets = file.targets.join(t('instructions.shared.listSep'));
  const values = { file: fileName(file.file) || targets };
  return (
    <ProblemDialog
      title={t('memory.broken.title', { targets })}
      problem={t(`memory.connectionDetail.${detail}`, undefined, detail)}
      reason={t(`memory.broken.${known ? detail : 'unreadable'}.why`, values)}
      onClose={onClose}
      extra={
        file.file && (
          <CopyButton
            value={file.file}
            title={t('common.copyPath')}
            label={t('common.copyPath')}
            copiedLabel={t('memory.copied')}
            errorMessage={t('memory.copyFailed')}
            unstyled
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
        {file.file && (
          <p className="font-mono text-[12px] text-ink-3 [overflow-wrap:anywhere]">{file.file}</p>
        )}
      </div>
    </ProblemDialog>
  );
}
