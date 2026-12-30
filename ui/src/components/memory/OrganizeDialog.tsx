import { useState } from 'react';
import { useOverviewQuery } from '../../hooks/useSharedQueries';
import { useT } from '../../i18n';
import OptionList from '../OptionList';
import PasteDialog, { PasteText } from './PasteDialog';

const MODES = ['dream', 'organize'] as const;

/** Hands an agent the text that makes it tidy the notes. Nothing is changed from here. */
export default function OrganizeDialog({ root, onClose }: { root: string; onClose: () => void }) {
  const t = useT();
  const { data: overview } = useOverviewQuery();
  // The text names the scope, so it is not offered before the scope is known.
  const ready =
    typeof overview?.isProjectMode === 'boolean' &&
    (!overview.isProjectMode || !!overview.projectRoot);
  const [mode, setMode] = useState<(typeof MODES)[number]>('dream');
  const prompt = ready
    ? `${t('memory.reviewContext', {
        root,
        scope: t(overview.isProjectMode ? 'app.project' : 'app.global'),
        projectRoot: overview.projectRoot ?? '—',
      })}\n\n${t(`memory.${mode}Prompt`, { root })}\n\n${t('memory.evidenceRules')}`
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
