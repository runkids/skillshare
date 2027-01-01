import { AlertCircle, Plug, Puzzle } from 'lucide-react';
import type { BundleItem } from '../../api/bundles';
import { useT } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { takenFailure } from './bundleSelection';
import McpRunDiff from '../bundles/McpRunDiff';

// Status labels stay English, as the other review dialogs' do.
const actionLabel: Record<BundleItem['action'], string> = {
  install: 'Add',
  update: 'Update',
  remove: 'Remove',
  up_to_date: 'Up to date',
  skipped: 'Skipped',
  blocked: 'Blocked',
  modified: 'Modified',
  conflict: 'Conflict',
};
const actionTone = (action: BundleItem['action']) =>
  action === 'blocked'
    ? 'bad'
    : action === 'conflict' || action === 'modified' || action === 'skipped'
      ? 'warn'
      : action === 'up_to_date'
        ? ''
        : 'inf';

interface Props {
  name: string;
  items: BundleItem[];
  /** The server's refusal, English; a taken name is worded here. */
  failure: string;
  /** Where the servers go, named. */
  agents: string;
  busy: boolean;
  /** The audit stopped these on apply: nothing was written. */
  blocked: boolean;
  /** The bundle's declaration changes even when no item does: Apply saves it. */
  redeclares?: boolean;
  onBack: () => void;
  onClose: () => void;
  onApply: () => void;
  onLeaveOut: () => void;
  /** Applies again accepting the findings shown, for the commit they came from. */
  onAcceptAudit: () => void;
}

/** What unpacking would write, as the Plugins review lists it; after Apply it is also where the audit's stop shows. */
export default function BundleReviewDialog({
  name,
  items,
  failure,
  agents,
  busy,
  blocked,
  redeclares,
  onBack,
  onClose,
  onApply,
  onLeaveOut,
  onAcceptAudit,
}: Props) {
  const t = useT();
  const stopped = items.filter((i) => i.action === 'blocked');
  const taken = takenFailure(failure);
  const message = blocked
    ? ''
    : taken
      ? t(taken.kind === 'skill' ? 'bundle.add.failSkill' : 'bundle.add.failServer', {
          name: taken.name,
        })
      : failure;
  const changes = redeclares || items.some((i) => i.action !== 'up_to_date');
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      ariaLabel={t('plugins.preview')}
      maxWidth="2xl"
      padding="none"
    >
      <DialogHeader
        title={t('plugins.preview')}
        subtitle={t('plugins.previewHelp')}
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db overflow-y-auto">
        {items.length > 0 && (
          <div className="ss-list">
            {items.map((item) => {
              const skill = item.kind === 'skill';
              return (
                <div key={`${item.kind}:${item.name}`} className="ss-r">
                  <span className={`ss-cat ${skill ? 'skill' : 'mcp'} sm`}>
                    {skill ? <Puzzle size={14} /> : <Plug size={14} />}
                  </span>
                  <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="truncate font-mono font-semibold" title={item.name}>
                      {item.name}
                    </span>
                    {/* A server update lists what changes, what it runs old → new included, and one the plugin added since lists what it runs. */}
                    {!skill &&
                    (item.action === 'update' || item.confirm) &&
                    item.details?.length ? (
                      <McpRunDiff details={item.details} />
                    ) : null}
                    <span
                      className={`text-xs text-ink-3 ${item.action === 'blocked' ? 'whitespace-pre-wrap font-mono' : ''}`}
                    >
                      {item.action === 'blocked' && item.reason
                        ? item.reason.trim()
                        : skill
                          ? t('bundle.add.review.skill')
                          : t('bundle.add.review.mcp', {
                              agents: agents || t('mcp.override.noAgents'),
                            })}
                    </span>
                  </span>
                  <span className={`ss-tag ${actionTone(item.action)}`}>
                    {actionLabel[item.action]}
                  </span>
                </div>
              );
            })}
          </div>
        )}
        {items.length > 0 && !changes && !blocked && (
          <p className="text-[13px] text-ink-2">{t('plugins.noChanges')}</p>
        )}
        {blocked && (
          <div role="alert" className="ss-note bad">
            <AlertCircle size={16} aria-hidden="true" />
            <span className="flex-1">
              {t('bundle.add.review.blocked', { names: stopped.map((i) => i.name).join(', ') })}
            </span>
          </div>
        )}
        {blocked && <p className="text-[13px] text-ink-2">{t('bundle.anywayHint')}</p>}
        {message && (
          <div role="alert" className="ss-note bad">
            <AlertCircle size={16} aria-hidden="true" />
            <span className="flex-1">{message}</span>
          </div>
        )}
        <p className="text-xs text-ink-3">{t('bundle.add.review.saved', { name })}</p>
      </div>
      <div className="df">
        <Button variant="ghost" className="mr-auto" disabled={busy} onClick={onBack}>
          {t('common.back')}
        </Button>
        <Button variant="ghost" disabled={busy} onClick={onClose}>
          {t('common.cancel')}
        </Button>
        {blocked ? (
          <>
            <Button variant="danger" disabled={busy} onClick={onAcceptAudit}>
              {t('bundle.add.review.anyway')}
            </Button>
            <Button loading={busy} onClick={onLeaveOut}>
              {t('bundle.add.review.leaveOut')}
            </Button>
          </>
        ) : (
          <Button loading={busy} disabled={!!failure || !changes} onClick={onApply}>
            {t('plugins.apply')}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}
