import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../api/client';
import BuiltinRulesSwitch, { BuiltinRulesHint } from '../components/audit/BuiltinRulesSwitch';
import Switch from '../components/Switch';
import ModeScene from '../components/ModeScene';
import PageHeader from '../components/PageHeader';
import Skeleton, { PageSkeleton } from '../components/Skeleton';
import Button from '../components/Button';
import UpdateDialog from '../components/UpdateDialog';
import PluginCopiesDialog from '../components/plugins/PluginCopiesDialog';
import type { VersionCheck } from '../api/client';
import { useUpdatePolicy } from '../hooks/useUpdatePolicy';
import { Select } from '../components/Select';
import { useToast } from '../components/Toast';
import { useAppContext } from '../context/AppContext';
import { Download, RotateCw } from 'lucide-react';
import { formatDateTime, useI18n, useT } from '../i18n';
import { shortenHome } from '../lib/paths';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { useCompiledRulesQuery, useOverviewQuery } from '../hooks/useSharedQueries';
import { clearAuditCache } from '../lib/auditCache';
import { invalidate } from '../lib/queryEvents';
import { segSlide } from '../lib/segSlide';
import Tabs, { TabLink } from '../components/Tabs';

const MODES = ['merge', 'copy', 'symlink'];
const SEVERITIES = ['CRITICAL', 'HIGH', 'MEDIUM', 'LOW', 'INFO'];
const LOG_LIMITS = [100, 500, 1000, 5000, 0];

/** The parts of config.yaml this page edits. Go marshals the struct field names. */
interface ConfigShape {
  Mode?: string;
  Audit?: { BlockThreshold?: string };
  Log?: { MaxEntries?: number | null };
}

export const SETTINGS_TABS = [
  { key: 'general', to: '/settings', labelKey: 'settings.tab.general' },
  { key: 'appearance', to: '/appearance', labelKey: 'settings.appearance.title' },
  { key: 'backup', to: '/backup', labelKey: 'settings.tab.backup' },
  { key: 'log', to: '/log', labelKey: 'settings.tab.log' },
  { key: 'doctor', to: '/doctor', labelKey: 'settings.tab.doctor' },
  { key: 'extensions', to: '/config?tab=extensions', labelKey: 'settings.tab.extensions' },
  { key: 'files', to: '/config', labelKey: 'settings.tab.files' },
] as const;

export function SettingsTabs({ current }: { current: string }) {
  const t = useT();
  return (
    // Seven tabs are wider than a phone, so the row scrolls there instead of widening the page.
    <Tabs
      slideKey="settings"
      className="max-sm:overflow-x-auto max-sm:pb-px max-sm:whitespace-nowrap"
      aria-label={t('layout.nav.settings')}
    >
      {SETTINGS_TABS.map((tab) => (
        <TabLink key={tab.key} to={tab.to} on={current === tab.key}>
          {t(tab.labelKey)}
        </TabLink>
      ))}
    </Tabs>
  );
}

export default function SettingsPage() {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const { isProjectMode, projectRoot } = useAppContext();
  const queryClient = useQueryClient();

  const overview = useOverviewQuery();
  const config = useQuery({
    queryKey: queryKeys.config,
    queryFn: () => api.getConfig(),
    staleTime: staleTimes.config,
  });
  const cfg = (config.data?.config ?? {}) as ConfigShape;
  const rules = useCompiledRulesQuery();
  const builtin = rules.data?.builtin;
  const [threshold, setThreshold] = useState<string | null>(null);
  const [copiesOpen, setCopiesOpen] = useState(false);
  const [manualUpgrade, setManualUpgrade] = useState<VersionCheck | null>(null);

  const patch = useMutation({
    mutationFn: (body: { mode?: string; logMaxEntries?: number; autoUpdateCheck?: boolean }) =>
      api.patchConfig(body),
    onSuccess: () => {
      void invalidate(queryClient, 'settingsSaved');
      toast(t('settings.toast.saved'), 'success');
    },
    onError: (e: Error) => toast(e.message, 'error'),
  });
  const setAuditThreshold = useMutation({
    mutationFn: (value: string) => api.setAuditThreshold(value),
    onSuccess: (res) => {
      setThreshold(res.threshold);
      void invalidate(queryClient, 'auditPolicyChanged');
      clearAuditCache(queryClient);
      toast(t('settings.toast.saved'), 'success');
    },
    onError: (e: Error) => toast(e.message, 'error'),
  });

  const home = isProjectMode ? projectRoot : overview.data?.configDir;
  const logLimit = cfg.Log?.MaxEntries ?? 1000;
  const updatePolicy = useUpdatePolicy();
  const manualCheck = useQuery({
    queryKey: queryKeys.manualVersionCheck,
    queryFn: () => api.getVersionCheck(true),
    enabled: false,
    retry: false,
  });
  const policy = updatePolicy.data;
  const manualResult = manualCheck.error ? undefined : manualCheck.data;
  // Installed versions come from the shared local check, so they show before any manual check.
  const versionCheck = useQuery({
    queryKey: queryKeys.versionCheck,
    queryFn: () => api.getVersionCheck(),
    staleTime: staleTimes.version,
  });
  const installed = manualResult ?? versionCheck.data;
  const updateAvailable =
    !!manualResult && (manualResult.cliUpdateAvailable || manualResult.skillUpdateAvailable);
  const ver = (s?: string) => (s && /^\d/.test(s) ? `v${s}` : s);

  return (
    <div className="ss-wrap animate-page-in">
      <PageHeader
        className="!mb-0"
        title={t('layout.nav.settings')}
        subtitle={`${t(isProjectMode ? 'app.project' : 'app.global')}${home ? ` · ${shortenHome(home)}` : ''}`}
      />
      <SettingsTabs current="general" />

      {/* Without the config, every control would show its default as the saved value. */}
      {!config.data ? (
        config.error ? (
          <div className="ss-note bad">
            <span className="flex-1">{config.error.message}</span>
          </div>
        ) : (
          <PageSkeleton />
        )
      ) : (
        <div className="flex flex-col gap-8">
          <section>
            <div className="ss-sec">
              <h2 className="ss-h2">{t('settings.source.title')}</h2>
            </div>
            <div className="ss-list">
              <div className="ss-setrow">
                <div className="l">
                  <b>{t('settings.source.folder')}</b>
                  <span>{t('settings.source.folderHint')}</span>
                </div>
                <bdi
                  dir="ltr"
                  className="truncate font-mono text-[13px] text-ink-2"
                  title={overview.data?.source}
                >
                  {shortenHome(overview.data?.source ?? '')}
                </bdi>
                <Link to="/config" className="ss-btn sm shrink-0">
                  {t('settings.source.change')}
                </Link>
              </div>
              {!isProjectMode && (
                <div className="ss-setrow flex-wrap">
                  <div className="l">
                    <b>{t('settings.source.mode')}</b>
                    <span>{t('settings.source.modeHint')}</span>
                  </div>
                  <div
                    ref={segSlide}
                    className="ss-seg shrink-0"
                    role="radiogroup"
                    aria-label={t('settings.source.mode')}
                  >
                    {MODES.map((m) => {
                      const on = (cfg.Mode || 'merge') === m;
                      return (
                        <button
                          key={m}
                          type="button"
                          role="radio"
                          aria-checked={on}
                          className={on ? 'on' : ''}
                          disabled={patch.isPending}
                          onClick={() => patch.mutate({ mode: m })}
                        >
                          {m}
                        </button>
                      );
                    })}
                  </div>
                  <div className="basis-full">
                    <ModeScene mode={cfg.Mode || 'merge'} />
                  </div>
                </div>
              )}
            </div>
          </section>

          <section>
            <div className="ss-sec">
              <h2 className="ss-h2">{t('settings.updates.title')}</h2>
            </div>
            <div className="ss-list">
              <div className="ss-setrow">
                <div className="l">
                  <b id="auto-update-label">{t('settings.updates.auto')}</b>
                  <span>
                    {t(
                      policy?.envOverride
                        ? 'settings.updates.environment'
                        : isProjectMode
                          ? 'settings.updates.global'
                          : 'settings.updates.hint',
                    )}
                  </span>
                </div>
                <Switch
                  aria-labelledby="auto-update-label"
                  checked={policy?.enabled ?? true}
                  disabled={!policy || isProjectMode || policy.envOverride || patch.isPending}
                  onChange={() => patch.mutate({ autoUpdateCheck: !policy?.enabled })}
                />
              </div>
              <div className="ss-setrow flex-wrap gap-y-3">
                <div className="l basis-64 gap-1.5">
                  <b>{t('settings.updates.version')}</b>
                  {installed && (
                    <div className="flex flex-wrap gap-1.5">
                      <code className={`ss-tag${manualResult?.cliUpdateAvailable ? ' warn' : ''}`}>
                        CLI {ver(installed.cliVersion)}
                        {manualResult?.cliUpdateAvailable && manualResult.cliLatest
                          ? ` → ${ver(manualResult.cliLatest)}`
                          : ''}
                      </code>
                      {installed.skillVersion && (
                        <code
                          className={`ss-tag${manualResult?.skillUpdateAvailable ? ' warn' : ''}`}
                        >
                          Skill {ver(installed.skillVersion)}
                          {manualResult?.skillUpdateAvailable && manualResult.skillLatest
                            ? ` → ${ver(manualResult.skillLatest)}`
                            : ''}
                        </code>
                      )}
                    </div>
                  )}
                  {manualCheck.error ? (
                    <div className="ss-st bad wrap" role="status">
                      {t('settings.updates.error')}
                    </div>
                  ) : manualResult ? (
                    <div className={`ss-st wrap ${updateAvailable ? 'warn' : 'ok'}`} role="status">
                      <div>
                        {t(
                          updateAvailable
                            ? 'settings.updates.available'
                            : 'settings.updates.current',
                        )}
                        <small className="text-[13px] font-normal text-ink-3">
                          {' '}
                          ·{' '}
                          {t('settings.updates.checkedAt', {
                            time: formatDateTime(manualCheck.dataUpdatedAt, locale, {
                              hour: '2-digit',
                              minute: '2-digit',
                              hour12: false,
                            }),
                          })}
                        </small>
                      </div>
                    </div>
                  ) : (
                    <span>{t('settings.updates.manualHint')}</span>
                  )}
                </div>
                <div className="flex shrink-0 flex-wrap justify-end gap-2">
                  <Button
                    variant="secondary"
                    loading={manualCheck.isFetching}
                    onClick={() => {
                      void manualCheck.refetch();
                    }}
                  >
                    {!manualCheck.isFetching && <RotateCw size={14} />}
                    {t(
                      manualCheck.error
                        ? 'settings.updates.retry'
                        : manualResult
                          ? 'settings.updates.recheck'
                          : 'settings.updates.check',
                    )}
                  </Button>
                  {manualResult && updateAvailable && (
                    <Button variant="primary" onClick={() => setManualUpgrade(manualResult)}>
                      <Download size={14} />
                      {t('updateDialog.updateNow')}
                    </Button>
                  )}
                </div>
              </div>
            </div>
            {manualUpgrade && (
              <UpdateDialog manualData={manualUpgrade} onDismiss={() => setManualUpgrade(null)} />
            )}
          </section>

          <section>
            <div className="ss-sec">
              <h2 className="ss-h2">{t('settings.safety.title')}</h2>
            </div>
            <div className="ss-list">
              <div className="ss-setrow">
                <div className="l">
                  <b id="builtin-rules-label">{t('settings.safety.builtin')}</b>
                  {rules.error ? (
                    <div className="ss-st bad wrap">{rules.error.message}</div>
                  ) : !builtin ? (
                    <Skeleton className="w-64 max-w-full" />
                  ) : builtin.enabled ? (
                    <span>
                      <BuiltinRulesHint builtin={builtin} />
                    </span>
                  ) : (
                    <div className="ss-st warn wrap">
                      <div>
                        <BuiltinRulesHint builtin={builtin} />
                      </div>
                    </div>
                  )}
                </div>
                {/* No switch until the saved state is known, so it never shows a wrong one. */}
                {builtin && !rules.error && (
                  <BuiltinRulesSwitch builtin={builtin} aria-labelledby="builtin-rules-label" />
                )}
              </div>
              <div className="ss-setrow">
                <div className="l">
                  <b>{t('settings.safety.threshold')}</b>
                  <span>{t('settings.safety.thresholdHint')}</span>
                </div>
                <Select
                  value={
                    threshold ?? rules.data?.threshold ?? cfg.Audit?.BlockThreshold ?? 'CRITICAL'
                  }
                  onChange={(v) => setAuditThreshold.mutate(v)}
                  disabled={setAuditThreshold.isPending}
                  className="w-[190px] shrink-0"
                  options={SEVERITIES.map((s) => ({
                    value: s,
                    label: t(
                      s === 'CRITICAL'
                        ? 'audit.threshold.criticalOnly'
                        : 'audit.threshold.andAbove',
                      { severity: s },
                    ),
                  }))}
                />
              </div>
              {!isProjectMode && (
                <div className="ss-setrow">
                  <div className="l">
                    <b>{t('settings.safety.logLimit')}</b>
                    <span>{t('settings.safety.logLimitHint')}</span>
                  </div>
                  <Select
                    value={String(logLimit)}
                    onChange={(v) => patch.mutate({ logMaxEntries: Number(v) })}
                    disabled={patch.isPending}
                    className="w-[190px] shrink-0"
                    options={LOG_LIMITS.map((n) => ({
                      value: String(n),
                      label:
                        n === 0
                          ? t('settings.safety.logUnlimited')
                          : t('settings.safety.logLast', { count: n }),
                    }))}
                  />
                </div>
              )}
            </div>
          </section>

          <section>
            <div className="ss-sec">
              <h2 className="ss-h2">{t('settings.storage.title')}</h2>
            </div>
            <div className="ss-list">
              <div className="ss-setrow">
                <div className="l">
                  <b>{t('settings.storage.pluginCopies')}</b>
                  <span>{t('settings.storage.pluginCopiesHint')}</span>
                </div>
                <Button
                  variant="secondary"
                  className="shrink-0"
                  onClick={() => setCopiesOpen(true)}
                >
                  {t('settings.storage.check')}
                </Button>
              </div>
            </div>
            <PluginCopiesDialog open={copiesOpen} onClose={() => setCopiesOpen(false)} />
          </section>
        </div>
      )}
    </div>
  );
}
