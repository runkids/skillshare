import { Link } from 'react-router-dom';
import { RefreshCw } from 'lucide-react';
import { targetMap, type PluginInventory } from '../../api/plugins';
import { isOmpTarget } from '../../api/ompExtensions';
import { isPiTarget } from '../../api/piExtensions';
import IconButton from '../IconButton';
import { RailGroup, RailRow, RailSection } from '../StatusRail';
import PluginDocsLink from './PluginDocsLink';
import { keyedText } from './outcomeText';
import { useT, plural } from '../../i18n';
import { useSlow } from '../../hooks/useSlow';
import RoamPlugins from './RoamPlugins';
import { useSyncedTargetsQuery } from '../../hooks/useSharedQueries';

interface Props {
  showRoam?: boolean;
  roamDialog?: { open: boolean; source?: string; failed?: boolean; setOpen: (v: boolean) => void };
  inventory: PluginInventory;
  /** The Agents that answered so far, by target, shown while the others are still being asked. */
  answered: Record<string, PluginInventory['hosts'][number]>;
  /** False while the Agents' CLIs are still being asked: their names are known, their state is not. */
  ready: boolean;
  refreshing: boolean;
  disabled: boolean;
  onRefresh: () => void;
}

/** Agents grouped by what you would do about them: use it, open it, leave it, or install its CLI. */
export default function PluginAgents({
  showRoam,
  roamDialog,
  inventory,
  answered,
  ready,
  refreshing,
  disabled,
  onRefresh,
}: Props) {
  const t = useT();
  // One Agent's CLI can hang on its own network call; say so instead of spinning in silence.
  const slow = useSlow(!ready, 10000);
  const definitions = inventory.targetDefinitions ?? [];
  const labels = targetMap(definitions);
  const label = (target: string) => labels[target]?.label ?? target;
  // Native registrations need not be managed by Skillshare; extension selection stays on each Pi and Oh My Pi target.
  const synced = useSyncedTargetsQuery().data?.targets ?? [];
  const extensionTargets = new Set(
    synced.filter((x) => isPiTarget(x) || isOmpTarget(x)).map((x) => x.name),
  );
  const manual = inventory.hosts.filter((h) => labels[h.target]?.operations.length === 0);
  const byStatus = (status: string) =>
    inventory.hosts.filter((h) => h.status === status && !manual.includes(h));
  const readyCount = byStatus('ready').length + Number(!!showRoam);
  const registered = (h: PluginInventory['hosts'][number]) =>
    h.installed.length > 0 && (
      <span className="shrink-0 text-xs text-ink-3">
        {t(plural('plugins.hostRegistered', h.installed.length), {
          count: h.installed.length,
        })}
      </span>
    );
  const reasoned = (hosts: PluginInventory['hosts']) =>
    hosts.map((h) => (
      <RailRow
        key={h.target}
        target={h.target}
        label={label(h.target)}
        dim
        sub={keyedText(t, h.errorKey, h.error, h.errorArgs)}
        detail={
          <>
            <span>{keyedText(t, h.errorKey, h.error, h.errorArgs)}</span>
            <PluginDocsLink target={h.target} label={label(h.target)} />
          </>
        }
      />
    ));

  return (
    <RailSection
      title={t('plugins.hostsTitle')}
      count={definitions.length + Number(!!showRoam)}
      action={
        <IconButton
          icon={<RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} />}
          label={t('plugins.refresh')}
          disabled={disabled || refreshing}
          onClick={onRefresh}
        />
      }
    >
      <p className="text-xs leading-normal text-ink-3">{t('plugins.hostsHelp')}</p>
      {!ready ? (
        <RailGroup
          label={t('plugins.hostsAsking')}
          foot={slow ? t('plugins.hostsSlow') : undefined}
        >
          {showRoam && <RoamPlugins dialog={roamDialog} />}
          {definitions.map((d) => {
            const h = answered[d.target];
            return (
              <RailRow
                key={d.target}
                target={d.target}
                label={d.label}
                dim={h?.status !== 'ready'}
                right={h ? registered(h) : <span className="ss-skel w-11 shrink-0" />}
              />
            );
          })}
        </RailGroup>
      ) : (
        <>
          {readyCount > 0 && (
            <RailGroup label={t('plugins.hostReady')} count={readyCount}>
              {byStatus('ready').map((h) => (
                <RailRow
                  key={h.target}
                  target={h.target}
                  label={label(h.target)}
                  right={registered(h)}
                  detail={
                    <>
                      <span>
                        {h.target === 'grok'
                          ? t('plugins.reason.grok')
                          : keyedText(t, h.noteKey || 'plugins.note.native', h.note, h.noteArgs)}
                      </span>
                      {h.version && (
                        <span className="break-all font-mono text-xs text-ink-3">{h.version}</span>
                      )}
                      {extensionTargets.has(h.target) && (
                        <Link
                          to={`/targets/${encodeURIComponent(h.target)}?tab=extensions`}
                          className="text-xs font-semibold text-ink-2 hover:text-ink"
                        >
                          {t('plugins.piExtensions', { name: label(h.target) })}
                        </Link>
                      )}
                      <PluginDocsLink target={h.target} label={label(h.target)} />
                    </>
                  }
                />
              ))}
              {showRoam && <RoamPlugins dialog={roamDialog} />}
            </RailGroup>
          )}
          {byStatus('blocked').length > 0 && (
            <RailGroup label={t('plugins.hostBlocked')} count={byStatus('blocked').length}>
              {reasoned(byStatus('blocked'))}
            </RailGroup>
          )}
          {manual.length > 0 && (
            <RailGroup
              label={t('plugins.hostManual')}
              count={manual.length}
              foot={t('plugins.hostManualHelp')}
            >
              {reasoned(manual)}
            </RailGroup>
          )}
          {/* One cause shared by every Agent here, so it is stated once instead of per row. */}
          {byStatus('missing').length > 0 && (
            <RailGroup
              label={t('plugins.hostMissing')}
              count={byStatus('missing').length}
              foot={t('plugins.hostMissingHelp')}
              fold
            >
              {byStatus('missing').map((h) =>
                h.errorArgs ? (
                  reasoned([h])[0]
                ) : (
                  <RailRow
                    key={h.target}
                    target={h.target}
                    label={label(h.target)}
                    dim
                    right={<PluginDocsLink target={h.target} label={label(h.target)} />}
                  />
                ),
              )}
            </RailGroup>
          )}
        </>
      )}
    </RailSection>
  );
}
