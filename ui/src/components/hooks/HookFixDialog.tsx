import { useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertCircle, Wrench } from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import type { HookEntry, HookProblem } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import CodeView from '../CodeView';
import ConfirmDialog from '../ConfirmDialog';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { useToast } from '../Toast';
import { agentOfKey, applyFix, fixText, keyLabel } from './hooksView';

interface Props {
  name: string;
  problem: HookProblem;
  entry: HookEntry;
  /** The hooks.projects root the hook belongs to; left out for the current scope's own. */
  project?: string;
  accounts: Record<string, string>;
  onClose: () => void;
  /** After the fixed hook is saved to the config. */
  onFixed: () => void;
}

/** Why sync refuses one hook and, when skillshare can rewrite it, the fix to copy or apply. */
export default function HookFixDialog({
  name,
  problem,
  entry,
  project,
  accounts,
  onClose,
  onFixed,
}: Props) {
  const t = useT();
  const { toast } = useToast();
  const [confirming, setConfirming] = useState(false);
  const [saving, setSaving] = useState(false);
  const fix = problem.fix;
  const agent = fix ? keyLabel(accounts, fix.binding) : '';
  const events = fix ? Object.keys(fix.events) : [];
  const event = events.join(', ');
  const text = fix ? fixText(fix) : '';

  const apply = async () => {
    if (!fix) return;
    setSaving(true);
    try {
      // Saved to the config only: the Agents' files change on the next sync, like any edit.
      await hooksApi.save({ ...(project && { project }), name, entry: applyFix(entry, fix) });
      toast(t('hooks.fix.applied', { name }), 'success');
      onFixed();
    } catch (e) {
      toast((e as Error).message, 'error');
      setSaving(false);
      setConfirming(false);
    }
  };

  return (
    <>
      <DialogShell
        open={!confirming}
        onClose={onClose}
        maxWidth="xl"
        padding="none"
        ariaLabel={t('hooks.fix.title', { name })}
      >
        <DialogHeader
          title={t('hooks.fix.title', { name })}
          subtitle={
            fix ? (
              <span className="flex flex-wrap items-center gap-1.5">
                <span className="ss-tag !font-sans">
                  <AgentIcon target={agentOfKey(accounts, fix.binding)} size={13} />
                  {agent}
                </span>
                {events.map((e) => (
                  <span key={e} className="ss-tag">
                    {e}
                  </span>
                ))}
              </span>
            ) : null
          }
          onClose={onClose}
        />
        <div className="db flex flex-col gap-4 overflow-y-auto">
          {fix ? (
            <>
              <div className="flex flex-col gap-1.5 text-ink-2">
                <p>{t('hooks.fix.why', { agent, event })}</p>
                <p>{t('hooks.fix.safe')}</p>
              </div>
              <div className="flex flex-col gap-2">
                <div className="flex items-center justify-between gap-3">
                  <p className="text-[13px] text-ink-2">{t('hooks.fix.replace', { event })}</p>
                  <CopyButton
                    value={text}
                    label={t('common.copy')}
                    copiedLabel={t('mcp.copied')}
                    className="ss-btn sm"
                    unstyled
                  />
                </div>
                <CodeView content={text} lang="json" className="max-h-72" />
              </div>
            </>
          ) : (
            <>
              <p className="text-ink-2">{t('hooks.fix.manual')}</p>
              <div className="ss-note bad">
                <AlertCircle size={16} />
                <span className="flex-1 whitespace-pre-wrap">{problem.message}</span>
              </div>
            </>
          )}
        </div>
        <div className="df">
          <Button variant="ghost" onClick={onClose}>
            {t('common.close')}
          </Button>
          <Link to="/config" className={`ss-btn ${fix ? '' : 'pri'}`} onClick={onClose}>
            {t('hooks.fix.openConfig')}
          </Link>
          {fix && (
            <Button variant="primary" onClick={() => setConfirming(true)}>
              <Wrench size={15} />
              {t('hooks.fix.apply')}
            </Button>
          )}
        </div>
      </DialogShell>
      <ConfirmDialog
        open={confirming}
        title={t('hooks.fix.confirmTitle', { name })}
        message={fix ? t('hooks.fix.confirmMessage', { event }) : ''}
        confirmText={t('hooks.fix.apply')}
        loading={saving}
        onCancel={() => setConfirming(false)}
        onConfirm={() => void apply()}
      />
    </>
  );
}

/** Above a hooks list while any hook sync refuses: every write waits for it, in every scope. */
export function HooksPausedNote({
  problems,
  className = '',
}: {
  problems: HookProblem[];
  className?: string;
}) {
  const t = useT();
  if (problems.length === 0) return null;
  const names = [...new Set(problems.map((p) => p.name))];
  return (
    <div className={`ss-note bad ${className}`} role="alert">
      <AlertCircle size={16} />
      <span className="flex flex-1 flex-col gap-0.5">
        <strong className="font-semibold text-ink">{t('hooks.fix.pausedTitle')}</strong>
        <span className="text-ink-2">
          {t(plural('hooks.fix.paused', names.length), {
            count: names.length,
            names: names.join(', '),
          })}
        </span>
      </span>
    </div>
  );
}
