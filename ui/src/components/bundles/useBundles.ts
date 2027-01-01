import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  bundlesApi,
  type BundleCheckResult,
  type BundleUpdateAccept,
  type BundleUpdateResult,
} from '../../api/bundles';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import { useToast } from '../Toast';
import { bundleChange, mcpOwners, skippedByUpdate } from './bundleView';

const EMPTY: never[] = [];

/**
 * The unpacked plugins and what their update check found. The check fetches every source, so it
 * runs only where `check` is set and at least one bundle exists, then stays fresh for a day;
 * `recheck` asks again.
 */
export function useBundles({ check = true }: { check?: boolean } = {}) {
  const list = useQuery({
    queryKey: queryKeys.bundles,
    queryFn: () => bundlesApi.list(),
    staleTime: staleTimes.config,
  });
  const bundles = list.data?.bundles ?? EMPTY;
  const checked = useQuery({
    queryKey: queryKeys.bundleCheck,
    queryFn: () => bundlesApi.check(),
    enabled: check && bundles.length > 0,
    staleTime: staleTimes.pluginCheck,
    retry: false,
  });
  const checks = useMemo(
    () =>
      new Map<string, BundleCheckResult>((checked.data?.results ?? EMPTY).map((r) => [r.name, r])),
    [checked.data],
  );
  /** MCP server name to the bundle that owns it. */
  const owners = useMemo(() => mcpOwners(bundles), [bundles]);
  return {
    bundles,
    checks,
    owners,
    checking: checked.isFetching,
    recheck: () => checked.refetch(),
  };
}

/**
 * Update and remove a bundle, with the toast and the cache refresh each one needs. An update the
 * audit stopped is kept in `stopped` for `BundleUpdatePrompt` to show, which may accept it.
 */
export function useBundleActions() {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState<string | null>(null);
  /** An update that stopped, and what was already accepted for it. */
  const [stopped, setStopped] = useState<{
    result: BundleUpdateResult;
    accepted: BundleUpdateAccept;
  } | null>(null);

  const update = async (name: string, accept: BundleUpdateAccept = {}) => {
    setBusy(name);
    try {
      const { result, failure } = await bundlesApi.update(name, accept);
      for (const warning of result?.warnings ?? []) toast(warning, 'warning');
      const skipped = result ? skippedByUpdate(result) : 0;
      const kept = skipped
        ? ` ${t(plural('bundle.manage.toast.keptEdited', skipped), { count: skipped })}`
        : '';
      switch (result?.status) {
        case 'updated':
          toast(
            (result.version
              ? t('bundle.manage.toast.updatedTo', { name, version: result.version })
              : t('bundle.manage.toast.updated', { name })) + kept,
            'success',
          );
          break;
        case 'up_to_date':
          toast(t('bundle.manage.toast.upToDate', { name }) + kept, 'info');
          break;
        case 'skipped':
          // The plugin still moves to the new version; only the skills named in `kept` stay behind.
          toast(
            (result.version
              ? t('bundle.manage.toast.updatedTo', { name, version: result.version })
              : t('bundle.manage.toast.skipped', { name })) + kept,
            'warning',
          );
          break;
        case 'needs_confirm':
        case 'security_blocked':
          setStopped({ result, accepted: accept });
          break;
        default:
          toast(
            t('bundle.manage.toast.failed', { name, error: result?.error || failure }),
            'error',
          );
      }
    } catch (err) {
      toast(
        t('bundle.manage.toast.failed', {
          name,
          error: err instanceof Error ? err.message : String(err),
        }),
        'error',
      );
    } finally {
      setBusy(null);
      // A partial write still changed skills and servers, so every outcome refreshes.
      void invalidate(queryClient, 'bundlesChanged');
    }
  };

  /** Removes the bundle for real, after the user confirmed the dry run. True when it went through. */
  const remove = async (name: string) => {
    setBusy(name);
    try {
      const { result, failure } = await bundlesApi.remove(name, false);
      for (const warning of result?.warnings ?? []) toast(warning, 'warning');
      // A failure can come with a result: part of the removal went through and the rest did not.
      if (failure || !result) {
        toast(t('bundle.manage.toast.removeFailed', { name, error: failure }), 'error');
        return false;
      }
      toast(t('bundle.manage.toast.removed', { name }), 'success');
      return true;
    } catch (err) {
      toast(
        t('bundle.manage.toast.removeFailed', {
          name,
          error: err instanceof Error ? err.message : String(err),
        }),
        'error',
      );
      return false;
    } finally {
      setBusy(null);
      void invalidate(queryClient, 'bundlesChanged');
    }
  };

  /**
   * Confirms the server changes, or accepts the findings, shown for the commit they came from. What
   * was accepted before goes again: a confirmed update can still stop at the audit.
   */
  const acceptStopped = async () => {
    if (!stopped) return;
    const shown = stopped;
    const { name, status, latestCommit } = shown.result;
    await update(name, {
      ...shown.accepted,
      ...(status === 'needs_confirm' ? { confirmMcp: true } : { acceptAudit: true }),
      commit: latestCommit,
    });
    // Closes once it went through; a new stop replaced `shown` and stays open.
    setStopped((now) => (now === shown ? null : now));
  };

  return {
    busy,
    update,
    remove,
    stopped,
    acceptStopped,
    dismissStopped: () => setStopped(null),
  };
}

/** The label of an update: "Update to 1.5.0", or just the plugin's name when no version is known. */
export function updateLabel(
  t: ReturnType<typeof useT>,
  name: string,
  check?: BundleCheckResult,
): string {
  const to = bundleChange(check)?.to;
  return to
    ? t('bundle.manage.updateTo', { version: to })
    : t('bundle.manage.updateNamed', { name });
}
