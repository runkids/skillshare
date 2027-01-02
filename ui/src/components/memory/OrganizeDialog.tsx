import { useState } from 'react';
import { useOverviewQuery } from '../../hooks/useSharedQueries';
import type { MemoryIndex } from '../../api/memory';
import { useT } from '../../i18n';
import OptionList from '../OptionList';
import PasteDialog, { PasteText } from './PasteDialog';
import { shownPrompt } from './memoryView';

const MODES = ['dream', 'organize'] as const;

/** Hands an agent the text that makes it tidy the notes. Nothing is changed from here. */
export default function OrganizeDialog({
  rootLabel,
  index,
  onClose,
}: {
  /** The notes folder as a copied text may name it. */
  rootLabel?: string;
  index?: MemoryIndex;
  onClose: () => void;
}) {
  const t = useT();
  const { data: overview } = useOverviewQuery();
  // The text names the scope, so it is not offered before the scope is known.
  const ready =
    typeof overview?.isProjectMode === 'boolean' &&
    (!overview.isProjectMode || !!overview.projectRoot);
  const [mode, setMode] = useState<(typeof MODES)[number]>('dream');
  // The files as they are, so the agent neither guesses a name nor looks for an index that is not there.
  const reading = index?.conflict
    ? t('memory.reviewRead.conflict', { index: index.conflict.join(' + ') })
    : index?.path
      ? t('memory.reviewRead.index', { index: index.path })
      : t('memory.reviewRead.none');
  const folder = rootLabel || '<root>';
  const prompt = ready
    ? shownPrompt(
        `${t('memory.reviewContext', {
          root: folder,
          scope: t(overview.isProjectMode ? 'app.project' : 'app.global'),
          // Enough to notice a conversation that runs in another project.
          projectRoot: overview.isProjectMode
            ? overview.projectLabel || t('memory.projectHidden')
            : '—',
        })}\n${reading}\n\n${t(`memory.${mode}Prompt`, { root: folder })}\n\n${t('memory.evidenceRules', { scope: overview.isProjectMode ? '-p' : '-g' })}`,
        t,
        overview.isProjectMode,
      )
    : '';
  return (
    <PasteDialog title={t('memory.tidy')} onClose={onClose}>
      <OptionList
        row
        value={mode}
        onChange={setMode}
        options={MODES.map((value) => ({
          value,
          label: t(`memory.${value}`),
          description: t(`memory.${value}Hint`),
        }))}
      />
      <PasteText
        key={mode}
        title={t(`memory.${mode}.paste`)}
        copyLabel={t('memory.copyPrompt')}
        value={prompt}
        ready={ready}
      />
      <p className="text-[13px] text-ink-2">{t('memory.approveStep')}</p>
    </PasteDialog>
  );
}
