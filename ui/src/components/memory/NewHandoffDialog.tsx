import { useState } from 'react';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Input, Textarea } from '../Input';
import { useToast } from '../Toast';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { checkoutLabel, validHandoffId } from './memoryView';
import { useDialogStep } from './useDialogStep';
import { useReturnFocus } from './useReturnFocus';

export interface HandoffDraft {
  id: string;
  content: string;
}

/** Writes a handoff in two steps: nothing is saved before the server's preview of it was shown. */
export default function NewHandoffDialog({
  draft,
  template,
  onDraft,
  onClose,
  onSaved,
}: {
  draft: HandoffDraft;
  /** The server's headings, which say nothing on their own. */
  template: string;
  onDraft: (draft: HandoffDraft) => void;
  onClose: () => void;
  onSaved: (handoff: MemoryHandoff) => Promise<void>;
}) {
  const t = useT();
  const { toast } = useToast();
  const { step, go, confirm, body } = useDialogStep<'edit' | 'preview'>('edit');
  const [preview, setPreview] = useState<MemoryHandoff | null>(null);
  /** The name the server refused, and completed handoffs keep theirs. */
  const [used, setUsed] = useState('');
  const [busy, setBusy] = useState(false);
  useReturnFocus(true);
  const badId = draft.id !== '' && !validHandoffId(draft.id);
  const filled = !!draft.content.trim() && draft.content.trim() !== template.trim();

  const run = async (action: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    try {
      await action();
    } catch (err) {
      if (err instanceof ApiError && err.code === 'memory_destination_exists') {
        setUsed(draft.id);
        if (step === 'preview') go('edit', 'back');
      } else {
        toast(instructionsErrorMessage(err, t), 'error');
      }
    } finally {
      setBusy(false);
    }
  };
  const showPreview = () =>
    run(async () => {
      setPreview(await api.previewMemoryHandoff(draft.id, draft.content));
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
      <div className="db !gap-4">
        <div key={body.key} {...body.props}>
          {step === 'edit' ? (
            <>
              <div className="flex flex-col gap-1.5">
                <Input
                  autoFocus
                  label={t('memory.handoff.name')}
                  className="font-mono"
                  value={draft.id}
                  onChange={(e) => onDraft({ ...draft, id: e.target.value })}
                  maxLength={64}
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
              <Textarea
                dir="auto"
                label={t('memory.handoff.content')}
                rows={13}
                className="font-mono !text-[13px] !leading-relaxed"
                value={draft.content}
                onChange={(e) => onDraft({ ...draft, content: e.target.value })}
                disabled={busy}
              />
            </>
          ) : (
            preview && (
              <>
                <div className="ss-note">
                  <span className="flex-1">{t('memory.handoff.secrets')}</span>
                </div>
                <dl className="ss-kv">
                  <dt>{t('memory.handoff.savedTo')}</dt>
                  <dd className="font-mono [overflow-wrap:anywhere]">
                    {shortenHome(preview.path)}
                  </dd>
                  {here && (
                    <>
                      <dt>{t('memory.handoff.here')}</dt>
                      <dd className="font-mono [overflow-wrap:anywhere]">{here}</dd>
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
        {step === 'edit' ? (
          <>
            <span className="flex-1" />
            <Button variant="ghost" size="sm" disabled={busy} onClick={onClose}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="primary"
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
            <Button variant="ghost" size="sm" disabled={busy} onClick={() => go('edit', 'back')}>
              {t('memory.handoff.edit')}
            </Button>
            <span className="flex-1" />
            <Button variant="primary" size="sm" loading={busy} onClick={() => confirm(save)}>
              {t('memory.handoff.save')}
            </Button>
          </>
        )}
      </div>
    </DialogShell>
  );
}
