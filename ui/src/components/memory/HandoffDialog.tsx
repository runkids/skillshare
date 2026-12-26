import { useState } from 'react';
import { Download } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import { formatDateTime, formatRelativeTime, useI18n, useT } from '../../i18n';
import { downloadText } from '../../lib/downloadText';
import Button from '../Button';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Input } from '../Input';
import MarkdownView from '../MarkdownView';
import { useToast } from '../Toast';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import HandoffStatus from './HandoffStatus';
import { checkoutLabel, ownerTooLong } from './memoryView';
import { useDialogStep } from './useDialogStep';
import { useReturnFocus } from './useReturnFocus';

/** One handoff: read it, then take it over or close it. Both ask first, against the version shown. */
export default function HandoffDialog({
  handoff,
  onClose,
  onRefresh,
  onClaimed,
}: {
  handoff: MemoryHandoff;
  onClose: () => void;
  onRefresh: () => Promise<unknown>;
  onClaimed: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const { step, go, confirm, body } = useDialogStep<'view' | 'claim' | 'complete'>('view');
  const [owner, setOwner] = useState('');
  const [busy, setBusy] = useState(false);
  useReturnFocus(true);
  // What the question was asked about. The list can refetch meanwhile, and a newer version sent
  // here would take over or close a handoff nobody read.
  const [asked, setAsked] = useState(handoff.version);
  const ask = (next: 'claim' | 'complete') => {
    setAsked(handoff.version);
    go(next, 'fwd');
  };
  const canClaim = !!owner.trim() && !ownerTooLong(owner);

  const change = async (write: () => Promise<unknown>, done: () => void) => {
    if (busy) return;
    setBusy(true);
    try {
      await write();
      await onRefresh();
      onClose();
      done();
    } catch (err) {
      if (err instanceof ApiError && err.code === 'memory_conflict') {
        // Someone else took or finished it. Show what it is now before anything else is done to it.
        await onRefresh();
        go('view', 'back');
        toast(t('memory.handoff.changed'), 'warning');
      } else {
        toast(instructionsErrorMessage(err, t), 'error');
      }
      setBusy(false);
    }
  };
  const claim = () =>
    change(() => api.claimMemoryHandoff(handoff.id, asked, owner.trim()), onClaimed);
  const complete = () =>
    change(
      () => api.completeMemoryHandoff(handoff.id, asked),
      () => toast(t('memory.handoff.completed'), 'success'),
    );

  const created = checkoutLabel(handoff.branch, handoff.commit);
  const otherBranch = handoff.warnings.includes('branch_mismatch');
  const mismatch = handoff.warnings.length > 0;
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth="2xl"
      padding="none"
      ariaLabel={handoff.id}
    >
      <DialogHeader
        title={handoff.id}
        titleClassName="[overflow-wrap:anywhere]"
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db !gap-4">
        <div key={body.key} {...body.props}>
          {step === 'view' ? (
            <>
              <dl className="ss-kv">
                <dt>{t('memory.handoff.status')}</dt>
                <dd>
                  <HandoffStatus handoff={handoff} />
                </dd>
                {created && (
                  <>
                    <dt>{t('memory.handoff.created')}</dt>
                    <dd className="font-mono [overflow-wrap:anywhere]">{created}</dd>
                  </>
                )}
                <dt>{t('memory.handoff.updated')}</dt>
                <dd>
                  <time
                    dateTime={handoff.updated_at}
                    title={formatDateTime(handoff.updated_at, locale)}
                  >
                    {formatRelativeTime(handoff.updated_at, locale)}
                  </time>
                </dd>
              </dl>
              <div className={`ss-note ${mismatch ? 'warn' : ''}`}>
                <div className="flex flex-1 flex-col gap-1">
                  {mismatch && (
                    <Mismatch
                      sentence={t(
                        otherBranch ? 'memory.handoff.otherBranch' : 'memory.handoff.otherCommit',
                      )}
                      current={
                        (otherBranch && handoff.current_branch) ||
                        checkoutLabel('', handoff.current_commit) ||
                        '—'
                      }
                    />
                  )}
                  <p>{t('memory.handoff.uncommitted')}</p>
                </div>
              </div>
              <div className="ss-list !shadow-none">
                <div className="max-h-[300px] overflow-y-auto px-5 py-4">
                  <MarkdownView>{handoff.content}</MarkdownView>
                </div>
              </div>
            </>
          ) : step === 'claim' ? (
            <>
              <p className="text-[14px] leading-relaxed">{t('memory.handoff.claimHint')}</p>
              <div className="flex flex-col gap-1.5">
                <Input
                  autoFocus
                  label={t('memory.handoff.owner')}
                  value={owner}
                  onChange={(e) => setOwner(e.target.value)}
                  placeholder={t('memory.handoff.ownerPlaceholder')}
                  disabled={busy}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.nativeEvent.isComposing && canClaim) confirm(claim);
                  }}
                />
                {ownerTooLong(owner) && (
                  <p className="text-[12px] text-bad">{t('memory.handoff.ownerTooLong')}</p>
                )}
              </div>
            </>
          ) : (
            <p className="text-[14px] leading-relaxed">{t('memory.handoff.completeHint')}</p>
          )}
        </div>
      </div>
      <div className="df flex-wrap">
        {step === 'view' ? (
          <>
            <span className="flex grow flex-wrap items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                onClick={() => downloadText(`${handoff.id}.md`, handoff.content, 'text/markdown')}
              >
                <Download size={14} />
                {t('memory.handoff.download')}
              </Button>
              <CopyButton
                value={`skillshare extras memory resume ${handoff.id} -p`}
                title={t('memory.handoff.copyResume')}
                label={t('memory.handoff.copyResume')}
                copiedLabel={t('memory.copied')}
                errorMessage={t('memory.copyFailed')}
                size={14}
                strokeWidth={2}
                unstyled
                className="ss-btn ghost sm"
              />
            </span>
            <span className="flex items-center gap-2">
              <Button variant="secondary" size="sm" onClick={() => ask('complete')}>
                {t('memory.handoff.complete')}
              </Button>
              {handoff.status === 'pending' && (
                <Button variant="primary" size="sm" onClick={() => ask('claim')}>
                  {t('memory.handoff.claim')}
                </Button>
              )}
            </span>
          </>
        ) : (
          <>
            <Button variant="ghost" size="sm" disabled={busy} onClick={() => go('view', 'back')}>
              {t('common.back')}
            </Button>
            <span className="flex-1" />
            {step === 'claim' ? (
              <Button
                variant="primary"
                size="sm"
                loading={busy}
                disabled={!canClaim}
                onClick={() => confirm(claim)}
              >
                {t('memory.handoff.claimConfirm')}
              </Button>
            ) : (
              <Button variant="primary" size="sm" loading={busy} onClick={() => confirm(complete)}>
                {t('memory.handoff.completeConfirm')}
              </Button>
            )}
          </>
        )}
      </div>
    </DialogShell>
  );
}

/** The sentence has a {current} place, drawn in mono. */
function Mismatch({ sentence, current }: { sentence: string; current: string }) {
  const [before, after] = sentence.split('{current}');
  return (
    <p>
      {before}
      <span className="font-mono [overflow-wrap:anywhere]">{current}</span>
      {after}
    </p>
  );
}
