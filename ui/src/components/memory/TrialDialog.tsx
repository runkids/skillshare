import { useState } from 'react';
import { Check, FileWarning, Plug } from 'lucide-react';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import Button from '../Button';
import EmptyState from '../EmptyState';
import Reveal from '../Reveal';
import PasteDialog, { PasteText } from './PasteDialog';
import { shownPrompt } from './memoryView';
import { useDialogStep } from './useDialogStep';

const STEPS = ['save', 'read', 'cleanup'] as const;

/** The value the trial writes into a note. The same one until this tab is closed. */
function trialMarker(root: string) {
  let value = `ss-${crypto.getRandomValues(new Uint32Array(2)).join('-')}`;
  try {
    const key = `skillshare:memory-trial:${root}`;
    value = sessionStorage.getItem(key) || value;
    sessionStorage.setItem(key, value);
  } catch {
    /* The trial still works while this page stays open. */
  }
  return value;
}

/** Asks a new conversation to read the notes: a set-up file does not prove that it does. */
export default function TrialDialog({
  root,
  rootLabel,
  file: found,
  conflict,
  connected,
  hasStale,
  onConnect,
  onClose,
}: {
  root: string;
  /** That folder as a copied text may name it. */
  rootLabel?: string;
  /** The note the value goes into, when there is one that may be changed. */
  file?: string;
  /** Two indexes stand side by side, and neither may be changed until they are merged. */
  conflict: boolean;
  /** Targets whose files say where the notes are. */
  connected: string[];
  /** One of them holds an old copy of its file. */
  hasStale: boolean;
  onConnect: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const [marker] = useState(() => trialMarker(root));
  // The value is looked for, and removed, where it was left, also when the notes change meanwhile.
  const [file] = useState(found);
  const { step, go, confirm, body } = useDialogStep<'save' | 'read' | 'cleanup' | 'done'>('save');
  const [failed, setFailed] = useState(false);
  const none = connected.length === 0;
  const at = step === 'done' ? STEPS.length : STEPS.indexOf(step);
  const move = (next: typeof step) => {
    setFailed(false);
    go(next, 'fwd');
  };
  const forward = (next: typeof step) =>
    confirm(() => {
      // The pressed button folds away with its step. Without the focus, the next step takes it.
      (document.activeElement as HTMLElement | null)?.blur();
      move(next);
    });
  const app = useAppContext();
  // The fresh conversation's prompt must not disclose the value it is asked to find.
  const prompt =
    step === 'done'
      ? ''
      : shownPrompt(
          t(`memory.trial.${step}.prompt`, {
            root: rootLabel || '<root>',
            file: file ?? '',
            ...(step === 'read' ? {} : { marker }),
          }),
          t,
          app.isProjectMode,
        );

  if (none)
    return (
      <PasteDialog title={t('memory.trial.dialog')} onClose={onClose}>
        <EmptyState
          icon={Plug}
          title={t('memory.trial.noneTitle')}
          description={t('memory.trial.noneHint')}
          action={
            <Button variant="secondary" size="sm" onClick={onConnect}>
              {t('memory.trial.connect')}
            </Button>
          }
        />
      </PasteDialog>
    );

  if (!file)
    return (
      <PasteDialog title={t('memory.trial.dialog')} onClose={onClose}>
        <EmptyState
          icon={FileWarning}
          title={t(conflict ? 'memory.fix.index_conflict.title' : 'memory.trial.noNoteTitle')}
          description={t(conflict ? 'memory.trial.mergeHint' : 'memory.trial.noNoteHint')}
        />
      </PasteDialog>
    );

  return (
    <PasteDialog title={t('memory.trial.dialog')} onClose={onClose}>
      <p className="text-[13px] leading-relaxed text-ink-2">{t('memory.trial.intro')}</p>
      <ol className="flex flex-col">
        {STEPS.map((name, i) => (
          <li key={name} className="relative ps-9 pb-4 last:pb-0">
            {i < STEPS.length - 1 && (
              <span aria-hidden className="absolute start-[11px] top-7 bottom-1 w-px bg-line-2" />
            )}
            <button
              type="button"
              className={`flex min-h-6 w-full cursor-pointer items-center text-start text-[13.5px] font-semibold hover:text-ink ${i === at ? '' : 'text-ink-2'}`}
              aria-current={i === at ? 'step' : undefined}
              onClick={() => move(name)}
            >
              <span
                aria-hidden
                className={`absolute start-0 grid size-6 place-items-center rounded-full border text-[12px] ${i === at ? 'border-pri bg-pri text-on-pri' : 'border-line-2'}`}
              >
                {i < at ? <Check size={13} className="text-ok" /> : i + 1}
              </span>
              {t(`memory.trial.${name}.title`)}
              {i < at && <span className="sr-only">{t('memory.trial.stepDone')}</span>}
            </button>
            <Reveal open={i === at}>
              {i === at && (
                <div {...body.props} className="flex flex-col gap-3.5 pt-3 pb-1 outline-none">
                  <PasteText
                    title={t(`memory.trial.${name}.where`)}
                    copyLabel={t('memory.trial.copy')}
                    value={prompt}
                    // The text may name the scope.
                    ready={!!app.version}
                  />
                  <div className="flex flex-col gap-0.5 text-[13px] leading-relaxed">
                    <h4 className="text-ink-3">{t('memory.trial.expect')}</h4>
                    <p className="[overflow-wrap:anywhere]">
                      {t(`memory.trial.${name}.answer`, { file, marker })}
                    </p>
                  </div>
                  {failed && (
                    <div role="alert" className="ss-note warn">
                      <div className="flex flex-1 flex-col gap-1.5 leading-relaxed">
                        <p>{t('memory.trial.try')}</p>
                        <ol className="list-decimal ps-5">
                          <li>{t('memory.trial.tryFresh')}</li>
                          {hasStale && <li>{t('memory.trial.trySync')}</li>}
                        </ol>
                        <p>{t('memory.trial.tryPath', { root: shortenHome(root) })}</p>
                      </div>
                    </div>
                  )}
                  <div className="flex flex-wrap gap-2">
                    {name === 'save' ? (
                      <Button variant="secondary" size="sm" onClick={() => forward('read')}>
                        {t('memory.trial.pasted')}
                      </Button>
                    ) : name === 'cleanup' ? (
                      <Button variant="secondary" size="sm" onClick={() => forward('done')}>
                        {t('memory.trial.cleaned')}
                      </Button>
                    ) : failed ? (
                      <Button variant="secondary" size="sm" onClick={() => setFailed(false)}>
                        {t('memory.trial.again')}
                      </Button>
                    ) : (
                      <>
                        <Button variant="secondary" size="sm" onClick={() => forward('cleanup')}>
                          {t('memory.trial.same')}
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => setFailed(true)}>
                          {t('memory.trial.different')}
                        </Button>
                      </>
                    )}
                  </div>
                </div>
              )}
            </Reveal>
          </li>
        ))}
      </ol>
      {step === 'done' && (
        <div {...body.props} role="status" className="ss-note ok !items-center outline-none">
          <div className="flex flex-1 flex-col gap-0.5">
            <b className="text-[13.5px]">{t('memory.trial.passed')}</b>
            <span className="text-ink-2">{t('memory.trial.passedHint')}</span>
          </div>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t('memory.trial.finish')}
          </Button>
        </div>
      )}
    </PasteDialog>
  );
}
