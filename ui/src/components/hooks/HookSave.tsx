/** Saving one hook, alone or with a sync, the same from the form and from the full editor. */
import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { RefreshCw } from 'lucide-react';
import { ApiError } from '../../api/http';
import { hooksApi } from '../../api/hooks';
import type { HookMutation, HookPreview, HookUnmanaged } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { shortenHome } from '../../lib/paths';
import { uniq } from '../../lib/uniq';
import AgentTile from '../AgentTile';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Checkbox } from '../Input';
import HooksPreview from './HooksPreview';
import { rootPlan, writes } from './hooksView';

interface SaveOptions {
  mutation: (replace: boolean) => HookMutation;
  /** Says what is missing and goes there, or true when the hook can be saved. */
  ready: () => boolean;
  /** After the hook was written, and the page's data marked stale. */
  onSaved: (synced: boolean, name: string) => void;
}

export function useHookSave({ mutation, ready, onSaved }: SaveOptions) {
  const cache = useQueryClient();
  const [plan, setPlan] = useState<HookPreview | null>(null);
  const [takeover, setTakeover] = useState(false);
  const [refreshed, setRefreshed] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const done = async (synced: boolean, name: string) => {
    await invalidate(cache, 'hooksChanged');
    if (synced) await invalidate(cache, 'hooksSynced');
    onSaved(synced, name);
  };
  const run = async (job: () => Promise<void>) => {
    setSaving(true);
    setError('');
    try {
      await job();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  };
  const save = () => {
    if (saving || !ready()) return;
    void run(async () => {
      const m = mutation(false);
      await hooksApi.save(m);
      await done(false, m.name!);
    });
  };
  const preview = async (replace: boolean) => {
    setPlan(await hooksApi.preview(mutation(replace)));
  };
  const openSync = () => {
    if (saving || !ready()) return;
    setTakeover(false);
    setRefreshed(false);
    void run(() => preview(false));
  };
  const sync = () =>
    run(async () => {
      const m = mutation(takeover);
      try {
        await hooksApi.configure(m, plan!.revision, true);
      } catch (e) {
        if (!(e instanceof ApiError) || e.status !== 409) {
          // The hook may be saved, and some files written, before the sync failed.
          await invalidate(cache, 'hooksChanged');
          await invalidate(cache, 'hooksSynced');
          throw e;
        }
        // Show what a sync would write now; nothing is written until it is confirmed again.
        await preview(takeover);
        setRefreshed(true);
        return;
      }
      await done(true, m.name!);
    });
  const take = () => {
    setTakeover(!takeover);
    void run(() => preview(!takeover));
  };

  return {
    plan,
    takeover,
    refreshed,
    saving,
    error,
    setError,
    run,
    done,
    save,
    openSync,
    sync,
    take,
    cancel: () => setPlan(null),
  };
}

type HookSave = ReturnType<typeof useHookSave>;

/** What a sync would write, to confirm before it does. */
export function HookSyncDialog({
  it,
  name,
  project,
  unmanaged,
}: {
  it: HookSave;
  name: string;
  project?: string;
  unmanaged?: HookUnmanaged[];
}) {
  const t = useT();
  if (!it.plan) return null;
  const planned = rootPlan(it.plan, project);
  // Taking over only replaces this hook's own registrations; another hook's conflict stays.
  const conflicts = planned.changes.some((c) => c.action === 'conflict' && c.name === name);
  // One sync writes everything that waits, so the other hooks in it are named.
  const others = uniq(
    planned.changes.filter((c) => writes(c) && c.name !== name).map((c) => c.name),
  );
  const writing = new Set(planned.changes.filter(writes).map((c) => c.path)).size;
  return (
    <DialogShell open onClose={it.cancel} maxWidth="3xl" padding="none" preventClose={it.saving}>
      <DialogHeader title={t('hooks.previewTitle')} onClose={it.cancel} />
      <div className="db flex flex-col gap-3">
        <p className="text-[13px] text-ink-2">
          {t(plural('hooks.compose.sync.files', writing), { count: String(writing) }) +
            (others.length
              ? t('hooks.compose.sync.others', { names: others.join(t('hooks.compose.sep')) })
              : '')}
        </p>
        {it.refreshed && <p className="ss-note warn">{t('hooks.compose.sync.refreshed')}</p>}
        <HooksPreview plan={planned} unmanaged={unmanaged} />
        {(conflicts || it.takeover) && (
          <Checkbox
            label={t('hooks.takeover')}
            checked={it.takeover}
            disabled={it.saving}
            onChange={it.take}
          />
        )}
        {planned.blocked && (
          <p className="text-[13px] text-ink-2">{t('hooks.compose.sync.blocked')}</p>
        )}
        {it.error && (
          <p role="alert" className="text-[13px] text-bad [overflow-wrap:anywhere]">
            {it.error}
          </p>
        )}
      </div>
      <div className="df flex-wrap">
        <span className="flex-1 text-[13px] text-ink-2">{t('hooks.previewNote')}</span>
        <Button variant="ghost" onClick={it.cancel} disabled={it.saving}>
          {t('common.back')}
        </Button>
        <Button variant="secondary" loading={it.saving} onClick={it.save}>
          {t('hooks.saveOnly')}
        </Button>
        <Button
          variant="primary"
          loading={it.saving}
          disabled={planned.blocked}
          onClick={() => void it.sync()}
        >
          <RefreshCw size={15} />
          {t('mcp.saveSync')}
        </Button>
      </div>
    </DialogShell>
  );
}

/** Save, and save and sync. */
export function SaveButtons({
  it,
  blocked,
  unchanged,
}: {
  it: HookSave;
  /** The names already taken are not known yet. */
  blocked?: boolean;
  /** Nothing to save; a sync may still have something to write. */
  unchanged: boolean;
}) {
  const t = useT();
  return (
    <>
      <Button
        variant="secondary"
        loading={it.saving && !it.plan}
        disabled={it.saving || blocked || unchanged}
        onClick={it.save}
      >
        {t('common.save')}
      </Button>
      <Button variant="primary" disabled={it.saving || blocked} onClick={it.openSync}>
        <RefreshCw size={15} />
        {t('mcp.saveSync')}
      </Button>
    </>
  );
}

/** The files a sync writes the hook to, for the foot of its window. */
export function SyncFiles({
  agents,
  paths,
  agentOf,
}: {
  agents: string[];
  paths: Record<string, string>;
  agentOf: (key: string) => string;
}) {
  const t = useT();
  const files = uniq(agents.map((a) => paths[a]).filter(Boolean)).map(shortenHome);
  if (!files.length) return null;
  return (
    <>
      <span className="hide-s">{t('hooks.compose.syncWrites')}</span>
      <span className="ss-stack">
        {agents.map((a) => (
          <AgentTile key={a} target={agentOf(a)} iconSize={13} title={paths[a]} />
        ))}
      </span>
      {files.length === 1 ? (
        <code dir="ltr">{files[0]}</code>
      ) : (
        <span>{t(plural('hooks.compose.fileCount', files.length), { count: files.length })}</span>
      )}
    </>
  );
}

export type Leaving = 'out' | 'back';

/** Asks before what was entered is thrown away. */
export function LeaveDialog({
  to,
  title,
  message,
  onStay,
  onLeave,
}: {
  to: Leaving | null;
  title: string;
  message: string;
  onStay: () => void;
  onLeave: (to: Leaving) => void;
}) {
  const t = useT();
  return (
    <ConfirmDialog
      open={to !== null}
      title={title}
      message={message}
      confirmText={t('hooks.compose.discard')}
      cancelText={t('hooks.keepEditing')}
      variant="danger"
      onCancel={onStay}
      onConfirm={() => {
        onStay();
        onLeave(to!);
      }}
    />
  );
}
