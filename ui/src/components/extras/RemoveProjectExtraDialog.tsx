import { useState } from 'react';
import { Check } from 'lucide-react';
import type { Extra } from '../../api/client';
import { joinFile, shortenHome } from '../../lib/paths';
import { useT } from '../../i18n';
import ConfirmDialog from '../ConfirmDialog';
import MonoText, { marked } from './MonoText';
import { bareExtraName, projectDest, relPathOf } from './projectExtras';

/** Mount it only while open, so the choice starts at "take the delivered files out" each time. */
export default function RemoveProjectExtraDialog({
  extra,
  loading,
  onCancel,
  onConfirm,
}: {
  extra: Extra;
  loading: boolean;
  onCancel: () => void;
  /** `prune`: also take what sync delivered out of the project folder. */
  onConfirm: (prune: boolean) => void;
}) {
  const t = useT();
  const [prune, setPrune] = useState(true);
  const project = extra.project ?? '';
  const delivered = extra.targets
    .map((tg) => projectDest(project, relPathOf(tg), extra.file ? tg.as || extra.file : undefined))
    .join(', ');
  const source = extra.file
    ? joinFile(shortenHome(extra.source_dir), extra.file)
    : shortenHome(extra.source_dir);
  const message = (
    <div className="flex flex-col gap-3.5">
      <p>
        <MonoText
          text={t(
            'extras.project.remove.message',
            marked({ project, name: bareExtraName(extra) }, ['name']),
          )}
        />
      </p>
      <button
        type="button"
        role="checkbox"
        aria-checked={prune}
        className="flex items-start gap-2.5 text-left"
        onClick={() => setPrune(!prune)}
        disabled={loading}
      >
        <span className={`ss-chk mt-0.5 shrink-0 ${prune ? 'on' : ''}`}>
          {prune && <Check size={12} strokeWidth={3} />}
        </span>
        <span className="flex flex-col gap-0.5">
          <span className="text-[13px] font-semibold text-ink">
            {t('extras.project.remove.prune')}
          </span>
          <span className="text-[13px]">
            <MonoText
              text={t('extras.project.remove.pruneHint', marked({ paths: delivered }, ['paths']))}
            />
          </span>
        </span>
      </button>
      <p className="text-[13px] text-ink-3">
        <MonoText text={t('extras.project.remove.keeps', marked({ source }, ['source']))} />
      </p>
    </div>
  );
  return (
    <ConfirmDialog
      open
      loading={loading}
      variant="danger"
      title={t('extras.removeConfirm.title')}
      message={message}
      confirmText={t('extras.removeConfirm.confirmText')}
      onCancel={onCancel}
      onConfirm={() => onConfirm(prune)}
    />
  );
}
