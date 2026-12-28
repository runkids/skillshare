import { useId, useState } from 'react';
import { ChevronDown } from 'lucide-react';
import { useOverviewQuery } from '../../hooks/useSharedQueries';
import { useT } from '../../i18n';
import Button from '../Button';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import OptionList from '../OptionList';
import Reveal from '../Reveal';

const MODES = ['dream', 'organize'] as const;

/** Hands an agent the text that makes it tidy the notes. Nothing is changed from here. */
export default function OrganizeDialog({ root, onClose }: { root: string; onClose: () => void }) {
  const t = useT();
  const promptId = useId();
  const { data: overview } = useOverviewQuery();
  // The text names the scope, so it is not offered before the scope is known.
  const ready =
    typeof overview?.isProjectMode === 'boolean' &&
    (!overview.isProjectMode || !!overview.projectRoot);
  const [mode, setMode] = useState<(typeof MODES)[number]>('dream');
  const [showPrompt, setShowPrompt] = useState(false);
  const prompt = ready
    ? `${t('memory.reviewContext', {
        root,
        scope: t(overview.isProjectMode ? 'app.project' : 'app.global'),
        projectRoot: overview.projectRoot ?? '—',
      })}\n\n${t(`memory.${mode}Prompt`, { root })}`
    : '';
  const steps = [`memory.${mode}.paste`, `memory.${mode}.propose`, 'memory.approveStep'];
  return (
    <DialogShell open onClose={onClose} padding="none" maxWidth="xl" ariaLabel={t('memory.tidy')}>
      <DialogHeader title={t('memory.tidy')} onClose={onClose} />
      <div className="db !gap-5">
        <OptionList
          value={mode}
          onChange={setMode}
          options={MODES.map((value) => ({
            value,
            label: t(`memory.${value}`),
            description: t(`memory.${value}Hint`),
          }))}
        />
        <ol className="flex flex-col gap-3">
          {steps.map((step, i) => (
            <li key={step} className="flex items-start gap-3 text-[13.5px]">
              <span
                aria-hidden="true"
                className="grid size-6 shrink-0 place-items-center rounded-full border border-line bg-sunken text-[12px] font-semibold text-ink-2"
              >
                {i + 1}
              </span>
              <span className="pt-0.5">{t(step)}</span>
            </li>
          ))}
        </ol>
        <Reveal open={showPrompt} className="-mt-5">
          <div
            id={promptId}
            className="ss-code mt-5 max-h-72 !overflow-y-auto whitespace-pre-wrap break-words"
          >
            {prompt}
          </div>
        </Reveal>
      </div>
      <div className="df justify-between">
        <Button
          variant="ghost"
          disabled={!ready}
          aria-expanded={showPrompt}
          aria-controls={promptId}
          onClick={() => setShowPrompt(!showPrompt)}
        >
          <ChevronDown
            size={14}
            className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${showPrompt ? 'rotate-180' : ''}`}
          />
          {t(showPrompt ? 'memory.hidePrompt' : 'memory.showPrompt')}
        </Button>
        <CopyButton
          key={mode}
          value={prompt}
          disabled={!ready}
          title={t('memory.copyPrompt')}
          label={t('memory.copyPrompt')}
          copiedLabel={t('memory.copied')}
          errorMessage={t('memory.copyFailed')}
          size={14}
          unstyled
          className="ss-btn pri"
        />
      </div>
    </DialogShell>
  );
}
