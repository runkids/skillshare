import { useState } from 'react';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { formatRelativeTime, useI18n, useT } from '../../i18n';
import { downloadText } from '../../lib/downloadText';
import { shortenHome } from '../../lib/paths';
import Button from '../Button';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import MarkdownView from '../MarkdownView';
import { useToast } from '../Toast';
import CopyForAgent from './CopyForAgent';
import { handoffSections, handoffSummary } from './handoffForm';
import { checkoutLabel, handoffErrorMessage } from './memoryView';
import { useDialogStep } from './useDialogStep';
import { useReturnFocus } from './useReturnFocus';

/** One handoff: read it, copy it for an agent, or close it; a closed one can be deleted. The agent
 *  records by itself that it took over, so nobody has to say here who that is. */
export default function HandoffDialog({
  handoff,
  onClose,
  onDeleted,
  onRefresh,
  focusNext,
}: {
  handoff: MemoryHandoff;
  onClose: () => void;
  onDeleted: () => void;
  onRefresh: () => Promise<unknown>;
  /** Where the focus goes when the row it was opened from is gone. */
  focusNext: () => HTMLElement | null;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const { isProjectMode } = useAppContext();
  const { step, go, confirm, body } = useDialogStep<'view' | 'complete' | 'delete'>('view');
  const [busy, setBusy] = useState(false);
  useReturnFocus(true, focusNext);
  const closed = handoff.status === 'completed';
  // What was read when closing or deleting it was asked for. The list can refetch meanwhile, and a
  // newer version sent here would act on a handoff nobody read.
  const [asked, setAsked] = useState(handoff.version);

  const apply = async () => {
    if (busy) return;
    setBusy(true);
    const project = isProjectMode ? undefined : handoff.project;
    try {
      if (step === 'delete') {
        await api.deleteMemoryHandoff(handoff.id, asked, project);
        onDeleted();
      } else {
        await api.completeMemoryHandoff(handoff.id, asked, project);
      }
      await onRefresh();
      onClose();
      toast(t(`memory.handoff.${step === 'delete' ? 'deleted' : 'completed'}`), 'success');
    } catch (err) {
      // Someone else may have taken, closed or deleted it. Show what it is now before anything else is
      // done to it; one that is gone takes this dialog along.
      await onRefresh();
      const changed = err instanceof ApiError && err.code === 'memory_conflict';
      if (changed) go('view', 'back');
      toast(handoffErrorMessage(err, t), changed ? 'warning' : 'error');
    } finally {
      setBusy(false);
    }
  };
  const ask = (what: 'complete' | 'delete') => {
    setAsked(handoff.version);
    go(what, 'fwd');
  };
  const title = handoffSummary(handoff.content).goal || handoff.id;
  const sections = handoffSections(handoff.content);
  const next = sections.find(({ field }) => field === 'next')?.body;
  // The title says the goal already, unless there is more to it.
  const rest = sections.filter(
    ({ field, heading, body: text }) =>
      field !== 'next' && (text !== title || (!!heading && field !== 'goal')),
  );
  const project = shortenHome(handoff.project ?? '');
  const facts = [
    ...(!isProjectMode && project ? [['project', project, handoff.project ?? '']] : []),
    ['file', shortenHome(handoff.path), handoff.path],
  ];
  const state = closed
    ? t('memory.handoff.closed')
    : handoff.owner
      ? t('memory.handoff.takenBy', { owner: handoff.owner })
      : t('memory.handoff.waiting');
  const otherBranch = handoff.warnings.includes('branch_mismatch');
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      maxWidth="2xl"
      padding="none"
      ariaLabel={title}
    >
      <DialogHeader
        title={step === 'view' ? title : t(`memory.handoff.${step}Title`)}
        titleClassName="[overflow-wrap:anywhere]"
        subtitle={
          step === 'view' ? `${state} · ${formatRelativeTime(handoff.updated_at, locale)}` : title
        }
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db">
        <div key={body.key} {...body.props}>
          {step === 'view' ? (
            <>
              {next && (
                <section className="flex flex-col gap-1 rounded-[var(--r-inner)] bg-sunken px-4 py-3.5">
                  <h3 className="text-[12.5px] text-ink-3">{t('memory.handoff.field.next')}</h3>
                  <MarkdownView size="lg" className="font-semibold !text-ink">
                    {next}
                  </MarkdownView>
                </section>
              )}
              {rest.length > 0 && (
                <div className="flex flex-col">
                  {rest.map(({ field, heading, body: text }, i) => {
                    const label = field ? t(`memory.handoff.field.${field}`) : heading;
                    return (
                      <section
                        key={i}
                        className={`flex flex-wrap gap-x-4 gap-y-1 py-3 ${i > 0 ? '[border-top:var(--sep)]' : 'pt-0'}`}
                      >
                        {label && (
                          <h3 className="w-full text-[13px] leading-[1.7] text-ink-3 [overflow-wrap:anywhere] sm:w-[116px]">
                            {label}
                          </h3>
                        )}
                        {text && (
                          <div className="min-w-0 flex-[1_1_260px]">
                            <MarkdownView>{text}</MarkdownView>
                          </div>
                        )}
                      </section>
                    );
                  })}
                </div>
              )}
              <dl className="flex flex-col gap-1.5 text-[12.5px]">
                {facts.map(([name, shown, value]) => (
                  <div key={name} className="flex items-center gap-x-4">
                    <dt className="w-[60px] shrink-0 text-ink-3 sm:w-[116px]">
                      {t(`memory.handoff.${name}`)}
                    </dt>
                    <dd className="flex min-w-0 flex-1 items-center gap-1">
                      <bdi className="min-w-0 truncate font-mono text-ink-2" title={value}>
                        {shown}
                      </bdi>
                      <CopyButton
                        value={value}
                        title={`${t('common.copyPath')}: ${shown}`}
                        copiedLabel={t('memory.copied')}
                        errorMessage={t('memory.copyFailed')}
                        copiedLabelClassName="sr-only"
                        size={13}
                        unstyled
                        className="ss-ib"
                      />
                    </dd>
                  </div>
                ))}
              </dl>
              <p className="text-[13px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
                {closed
                  ? t('memory.handoff.closedHint')
                  : handoff.project_missing
                    ? t('memory.handoff.goneHint', { project })
                    : handoff.owner
                      ? t('memory.handoff.takenHint', { owner: handoff.owner })
                      : isProjectMode
                        ? t('memory.handoff.pasteWhere')
                        : project
                          ? t('memory.handoff.pasteProject', { project })
                          : t('memory.handoff.pasteAnywhere')}
                {!closed && handoff.warnings.length > 0 && (
                  <>
                    {' '}
                    {t(otherBranch ? 'memory.handoff.otherBranch' : 'memory.handoff.otherCommit', {
                      created: handoff.branch ?? '',
                      current: handoff.current_branch || checkoutLabel('', handoff.current_commit),
                    })}
                  </>
                )}
              </p>
            </>
          ) : (
            <p className="text-[14px] leading-relaxed">{t(`memory.handoff.${step}Hint`)}</p>
          )}
        </div>
      </div>
      <div className="df flex-wrap">
        {step === 'view' ? (
          <>
            {!closed && (
              <Button variant="ghost" size="sm" onClick={() => ask('complete')}>
                {t('memory.handoff.close')}
              </Button>
            )}
            <Button
              variant="ghost"
              size="sm"
              onClick={() => downloadText(`${handoff.id}.md`, handoff.content, 'text/markdown')}
            >
              {t('memory.handoff.download')}
            </Button>
            <span className="flex-1" />
            {closed ? (
              <Button variant="danger" size="sm" onClick={() => ask('delete')}>
                {t('memory.handoff.delete')}
              </Button>
            ) : (
              !handoff.project_missing && (
                <CopyForAgent handoff={handoff} primary={!handoff.owner} />
              )
            )}
          </>
        ) : (
          <>
            <Button variant="ghost" size="sm" disabled={busy} onClick={() => go('view', 'back')}>
              {t('common.back')}
            </Button>
            <span className="flex-1" />
            <Button
              variant={step === 'delete' ? 'danger' : 'primary'}
              size="sm"
              loading={busy}
              onClick={() => confirm(apply)}
            >
              {t(`memory.handoff.${step === 'delete' ? 'delete' : 'close'}`)}
            </Button>
          </>
        )}
      </div>
    </DialogShell>
  );
}
