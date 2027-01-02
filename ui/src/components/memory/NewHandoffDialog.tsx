import { useState } from 'react';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import Button from '../Button';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Input, Textarea } from '../Input';
import { useToast } from '../Toast';
import { HANDOFF_HEADINGS, handoffMarkdown } from './handoffForm';
import type { HandoffForm } from './handoffForm';
import { agentPrompt, checkoutLabel, handoffErrorMessage, validHandoffId } from './memoryView';
import { useDialogStep } from './useDialogStep';

export type HandoffDraft = HandoffForm & { id: string };

/** Asks an agent to save a handoff, or lets one be written here. Nothing typed here is saved before
 *  the server's preview of it was shown. */
export default function NewHandoffDialog({
  draft,
  onDraft,
  onClose,
  onSaved,
}: {
  draft: HandoffDraft;
  onDraft: (draft: HandoffDraft) => void;
  onClose: () => void;
  onSaved: (handoff: MemoryHandoff) => Promise<void>;
}) {
  const t = useT();
  const { toast } = useToast();
  const { isProjectMode } = useAppContext();
  // Something already written is what the dialog is opened again for.
  const { step, go, confirm, body } = useDialogStep<'ask' | 'write' | 'preview'>(
    Object.values(draft).some((value) => value.trim()) ? 'write' : 'ask',
  );
  const [preview, setPreview] = useState<MemoryHandoff | null>(null);
  /** The name the server refused, and completed handoffs keep theirs. */
  const [used, setUsed] = useState('');
  const [busy, setBusy] = useState(false);
  const badId = draft.id !== '' && !validHandoffId(draft.id);
  const filled = !!draft.goal.trim() && !!draft.next.trim();

  const run = async (action: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    try {
      await action();
    } catch (err) {
      if (err instanceof ApiError && err.code === 'memory_destination_exists') {
        setUsed(draft.id);
        if (step === 'preview') go('write', 'back');
      } else {
        toast(handoffErrorMessage(err, t), 'error');
      }
    } finally {
      setBusy(false);
    }
  };
  const showPreview = () =>
    run(async () => {
      setPreview(await api.previewMemoryHandoff(draft.id, handoffMarkdown(draft)));
      go('preview', 'fwd');
    });
  // What was shown is what is saved.
  const save = () =>
    run(async () => {
      if (preview) await onSaved(await api.createMemoryHandoff(preview.id, preview.content));
    });
  const here = checkoutLabel(preview?.branch, preview?.commit);
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth="2xl"
      padding="none"
      ariaLabel={t('memory.handoff.new')}
    >
      <DialogHeader title={t('memory.handoff.new')} onClose={onClose} closeDisabled={busy} />
      <div className="db">
        <div key={body.key} {...body.props}>
          {step === 'ask' ? (
            <>
              <ol className="flex flex-col gap-3.5">
                {([1, 2, 3] as const).map((n) => (
                  <li key={n} className="flex gap-3 text-[14px] leading-6">
                    <span
                      aria-hidden
                      className="grid size-6 shrink-0 place-items-center rounded-full bg-sunken text-[12.5px] font-semibold text-ink-2"
                    >
                      {n}
                    </span>
                    <span className="min-w-0 flex-1">{t(`memory.handoff.step${n}`)}</span>
                  </li>
                ))}
              </ol>
              {!isProjectMode && (
                <p className="text-[13px] leading-relaxed text-ink-2">
                  {t('memory.handoff.newHint')}
                </p>
              )}
            </>
          ) : step === 'write' ? (
            <>
              <div className="flex flex-col gap-1.5">
                <Input
                  autoFocus
                  label={t('memory.handoff.name')}
                  placeholder={t('memory.handoff.hint.id')}
                  className="font-mono"
                  value={draft.id}
                  onChange={(e) => onDraft({ ...draft, id: e.target.value })}
                  maxLength={64}
                  required
                  disabled={busy}
                  aria-invalid={badId || used === draft.id || undefined}
                />
                <p className={`text-[12px] ${badId ? 'text-bad' : 'text-ink-3'}`}>
                  {t('memory.handoff.nameHint')}
                </p>
                {used !== '' && used === draft.id && (
                  <p role="alert" className="text-[12px] text-bad">
                    {t('memory.handoff.nameUsed')}
                  </p>
                )}
              </div>
              {HANDOFF_HEADINGS.map(([field]) => (
                <Textarea
                  key={field}
                  dir="auto"
                  rows={1}
                  label={t(`memory.handoff.field.${field}`)}
                  placeholder={t(`memory.handoff.hint.${field}`)}
                  className="field-sizing-content !min-h-0 max-h-[160px]"
                  value={draft[field]}
                  onChange={(e) => onDraft({ ...draft, [field]: e.target.value })}
                  required={field === 'goal' || field === 'next'}
                  disabled={busy}
                />
              ))}
              <p className="text-[12px] text-ink-3">{t('memory.handoff.required')}</p>
            </>
          ) : (
            preview && (
              <>
                <div className="ss-note">
                  <span className="flex-1">{t('memory.handoff.secrets')}</span>
                </div>
                <dl className="ss-kv">
                  <dt>{t('memory.handoff.savedTo')}</dt>
                  <dd dir="ltr" className="font-mono [overflow-wrap:anywhere] rtl:text-right">
                    {shortenHome(preview.path)}
                  </dd>
                  {here && (
                    <>
                      <dt>{t('memory.handoff.here')}</dt>
                      <dd dir="ltr" className="font-mono [overflow-wrap:anywhere] rtl:text-right">
                        {here}
                      </dd>
                    </>
                  )}
                </dl>
                <pre
                  dir="auto"
                  className="ss-code max-h-[300px] !overflow-y-auto !whitespace-pre-wrap [overflow-wrap:anywhere]"
                >
                  {preview.content}
                </pre>
              </>
            )
          )}
        </div>
      </div>
      <div className="df flex-wrap">
        {step === 'ask' ? (
          <>
            <Button variant="ghost" size="sm" onClick={() => go('write', 'fwd')}>
              {t('memory.handoff.writeOwn')}
            </Button>
            <span className="flex-1" />
            <CopyButton
              value={agentPrompt(
                t(isProjectMode ? 'memory.handoff.savePrompt' : 'memory.handoff.savePromptGlobal'),
                t,
              )}
              title={t('memory.handoff.copy')}
              label={t('memory.handoff.copy')}
              copiedLabel={t('memory.copied')}
              errorMessage={t('memory.copyFailed')}
              size={14}
              unstyled
              animateWidth
              className="ss-btn sm"
            />
          </>
        ) : step === 'write' ? (
          <>
            <Button variant="ghost" size="sm" disabled={busy} onClick={() => go('ask', 'back')}>
              {t('memory.handoff.askInstead')}
            </Button>
            <span className="flex-1" />
            <Button
              variant="secondary"
              size="sm"
              loading={busy}
              disabled={!validHandoffId(draft.id) || used === draft.id || !filled}
              onClick={() => void showPreview()}
            >
              {t('memory.handoff.preview')}
            </Button>
          </>
        ) : (
          <>
            <Button variant="ghost" size="sm" disabled={busy} onClick={() => go('write', 'back')}>
              {t('memory.handoff.edit')}
            </Button>
            <span className="flex-1" />
            <Button variant="secondary" size="sm" loading={busy} onClick={() => confirm(save)}>
              {t('memory.handoff.save')}
            </Button>
          </>
        )}
      </div>
    </DialogShell>
  );
}
