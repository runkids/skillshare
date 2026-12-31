import { Plug, ShieldAlert } from 'lucide-react';
import { useT } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import McpRunDiff from './McpRunDiff';
import type { useBundleActions } from './useBundles';

/**
 * An update that stopped before writing anything: either MCP servers would be added or changed,
 * which the user confirms, or the audit stopped a skill, which "Update anyway" accepts. Both hold
 * for the commit shown.
 */
export default function BundleUpdatePrompt({
  actions,
}: {
  actions: ReturnType<typeof useBundleActions>;
}) {
  const t = useT();
  if (!actions.stopped) return null;
  const { result } = actions.stopped;
  const confirm = result.status === 'needs_confirm';
  const busy = actions.busy === result.name;
  const title = t(confirm ? 'bundle.manage.confirm.title' : 'install.blocked.title');
  const shown = (result.items ?? []).filter((i) => (confirm ? i.confirm : i.action === 'blocked'));
  return (
    <DialogShell
      open
      onClose={actions.dismissStopped}
      preventClose={busy}
      ariaLabel={title}
      maxWidth="2xl"
      padding="none"
    >
      <DialogHeader
        title={title}
        subtitle={<span className="font-mono">{result.name}</span>}
        onClose={actions.dismissStopped}
        closeDisabled={busy}
      />
      <div className="db overflow-y-auto">
        <div className={`ss-note ${confirm ? 'warn' : 'bad'}`}>
          {confirm ? (
            <Plug size={16} aria-hidden="true" />
          ) : (
            <ShieldAlert size={16} aria-hidden="true" />
          )}
          <span className="flex-1">
            {confirm
              ? t('bundle.manage.confirm.body', { name: result.name })
              : t('bundle.manage.blocked', {
                  name: result.name,
                  names: shown.map((i) => i.name).join(', '),
                })}
          </span>
        </div>
        {confirm ? (
          <div className="ss-list">
            {shown.map((item) => (
              <div key={item.name} className="ss-r !items-start">
                <span className="ss-cat mcp sm">
                  <Plug size={14} />
                </span>
                <span className="flex min-w-0 flex-1 flex-col gap-2">
                  <span className="truncate font-mono font-semibold">{item.name}</span>
                  <McpRunDiff details={item.details ?? []} />
                </span>
                {/* Status labels stay English, as in the review dialog. */}
                {item.action === 'install' && <span className="ss-tag inf">Add</span>}
              </div>
            ))}
          </div>
        ) : (
          shown.map((item) => (
            <pre key={item.name} className="ss-pre text-xs whitespace-pre-wrap">
              {item.reason}
            </pre>
          ))
        )}
        {!confirm && <p className="text-[13px] text-ink-2">{t('bundle.anywayHint')}</p>}
      </div>
      <div className="df">
        {confirm ? (
          <>
            <span className="flex-1" />
            <Button variant="ghost" disabled={busy} onClick={actions.dismissStopped}>
              {t('common.cancel')}
            </Button>
            <Button loading={busy} onClick={() => void actions.acceptStopped()}>
              {t('bundle.manage.confirm.apply')}
            </Button>
          </>
        ) : (
          <>
            <Button variant="danger" loading={busy} onClick={() => void actions.acceptStopped()}>
              {t('bundle.manage.anyway')}
            </Button>
            <span className="flex-1" />
            <Button variant="primary" disabled={busy} onClick={actions.dismissStopped}>
              {t('common.cancel')}
            </Button>
          </>
        )}
      </div>
    </DialogShell>
  );
}
