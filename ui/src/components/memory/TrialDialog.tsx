import { useState } from 'react';
import { Check, CircleCheck, Plug } from 'lucide-react';
import { useT } from '../../i18n';
import Button from '../Button';
import CopyButton from '../CopyButton';
import SplitDialog from '../SplitDialog';
import { useDialogStep } from './useDialogStep';
import { useReturnFocus } from './useReturnFocus';

const STEPS = ['save', 'read', 'cleanup'] as const;

/** The value the trial writes into INDEX.md. The same one until this tab is closed. */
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
  connected,
  hasStale,
  onConnect,
  onClose,
}: {
  root: string;
  /** Targets whose files say where the notes are. */
  connected: string[];
  /** One of them holds an old copy of its file. */
  hasStale: boolean;
  onConnect: () => void;
  onClose: () => void;
}) {
  const t = useT();
  useReturnFocus(true);
  const [marker] = useState(() => trialMarker(root));
  const { step, go, confirm, body } = useDialogStep<'save' | 'read' | 'cleanup' | 'done'>('save');
  const [failed, setFailed] = useState(false);
  const none = connected.length === 0;
  const at = step === 'done' ? STEPS.length : STEPS.indexOf(step);
  const move = (next: typeof step, way: 'fwd' | 'back' = 'fwd') => {
    setFailed(false);
    go(next, way);
  };
  const forward = (next: typeof step) => confirm(() => move(next));
  // The fresh conversation's prompt must not disclose the value it is asked to find.
  const prompt =
    step === 'done'
      ? ''
      : t(`memory.trial.${step}.prompt`, step === 'read' ? { root } : { root, marker });

  return (
    <SplitDialog
      title={t('memory.trial.dialog')}
      onClose={onClose}
      pane={
        <div key={body.key} {...body.props} className={`${body.props.className} !gap-[18px] p-5`}>
          {none ? (
            <div className="flex flex-col items-center gap-3 px-5 py-10 text-center">
              <Plug size={24} className="text-ink-3" />
              <b className="text-[15px]">{t('memory.trial.noneTitle')}</b>
              <span className="text-[13px] text-ink-2">{t('memory.trial.noneHint')}</span>
              <Button variant="primary" size="sm" onClick={onConnect}>
                {t('memory.trial.connect')}
              </Button>
            </div>
          ) : step === 'done' ? (
            <div role="status" className="flex flex-col items-center gap-2 px-5 py-10 text-center">
              <CircleCheck size={26} className="text-ok" />
              <b className="text-[15px]">{t('memory.trial.passed')}</b>
              <span className="text-[13px] text-ink-2">{t('memory.trial.passedHint')}</span>
            </div>
          ) : (
            <>
              <div className="flex flex-col gap-2">
                <h3 className="text-[12px] text-ink-3">{t(`memory.trial.${step}.where`)}</h3>
                <div className="flex flex-col items-start gap-3 rounded-[var(--r-inner)] border border-line bg-surface px-4 py-3.5">
                  <p
                    dir="auto"
                    data-testid="trial-prompt"
                    className="text-[13.5px] leading-relaxed [overflow-wrap:anywhere]"
                  >
                    {prompt}
                  </p>
                  <CopyButton
                    key={step}
                    value={prompt}
                    title={t('memory.trial.copy')}
                    label={t('memory.trial.copy')}
                    copiedLabel={t('memory.copied')}
                    errorMessage={t('memory.copyFailed')}
                    size={14}
                    unstyled
                    className="ss-btn pri sm"
                  />
                </div>
              </div>
              <div className="flex flex-col gap-2">
                <h3 className="text-[12px] text-ink-3">{t('memory.trial.expect')}</h3>
                <p className="rounded-[var(--r-inner)] border border-line px-4 py-3.5 text-[13.5px] leading-relaxed [overflow-wrap:anywhere]">
                  {t(`memory.trial.${step}.answer`, { root, marker })}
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
                    <p>{t('memory.trial.tryPath')}</p>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      }
      footer={
        <>
          <span className="flex-1" />
          {none ? (
            <Button variant="ghost" size="sm" onClick={onClose}>
              {t('common.close')}
            </Button>
          ) : step === 'done' ? (
            <Button variant="primary" size="sm" onClick={onClose}>
              {t('memory.trial.finish')}
            </Button>
          ) : step === 'save' ? (
            <Button variant="primary" size="sm" onClick={() => forward('read')}>
              {t('memory.trial.pasted')}
            </Button>
          ) : step === 'cleanup' ? (
            <Button variant="primary" size="sm" onClick={() => forward('done')}>
              {t('memory.trial.cleaned')}
            </Button>
          ) : failed ? (
            <Button variant="primary" size="sm" onClick={() => setFailed(false)}>
              {t('memory.trial.again')}
            </Button>
          ) : (
            <>
              <Button variant="ghost" size="sm" onClick={() => setFailed(true)}>
                {t('memory.trial.different')}
              </Button>
              <Button variant="primary" size="sm" onClick={() => forward('cleanup')}>
                {t('memory.trial.same')}
              </Button>
            </>
          )}
        </>
      }
    >
      <p className="text-[13.5px] leading-relaxed text-ink-2">{t('memory.trial.intro')}</p>
      <ol className="ss-list !shadow-none">
        {STEPS.map((name, i) => (
          <li key={name}>
            <button
              type="button"
              className={`ss-r link w-full !min-h-[50px] text-start ${i === at ? 'sel' : ''}`}
              aria-current={i === at ? 'step' : undefined}
              disabled={none}
              onClick={() => move(name, i < at ? 'back' : 'fwd')}
            >
              <span
                aria-hidden
                className="grid size-[22px] shrink-0 place-items-center rounded-full border border-line-2 text-[12px] font-semibold"
              >
                {i < at ? <Check size={13} className="text-ok" /> : i + 1}
              </span>
              <span className="flex-1 text-[13.5px] font-semibold">
                {t(`memory.trial.${name}.title`)}
              </span>
              {i < at && <span className="sr-only">{t('memory.trial.stepDone')}</span>}
            </button>
          </li>
        ))}
      </ol>
    </SplitDialog>
  );
}
