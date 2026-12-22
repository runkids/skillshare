import { useState } from 'react';
import {
  sharedSelected,
  targetMap,
  type PluginInventory,
  type PluginTarget,
} from '../../api/plugins';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Switch from '../Switch';
import { useT } from '../../i18n';
import { LocalTag } from './PluginList';

interface Props {
  inventory: PluginInventory;
  name: string;
  busy: boolean;
  /** Why the last save failed; the page's alert sits behind this dialog. */
  failure: string;
  /** Resolves to whether it saved; the dialog closes when it did. */
  onSave: (picks: { target: PluginTarget; selected: boolean }[]) => Promise<boolean>;
  onClose: () => void;
}

/** This machine's own on/off for each Agent of a plugin; other machines keep what shared config says. */
export default function PluginLocalDialog({
  inventory,
  name,
  busy,
  failure,
  onSave,
  onClose,
}: Props) {
  const t = useT();
  const labels = targetMap(inventory.targetDefinitions);
  const rows = (
    Object.entries(inventory.packages[name]?.bindings ?? {}) as [
      PluginTarget,
      NonNullable<PluginInventory['packages'][string]['bindings'][PluginTarget]>,
    ][]
  ).map(([target, b]) => ({
    target,
    original: b.sync !== false,
    local: !!b.machineLocal,
    shared: sharedSelected(b),
    // As the row's own toggle: a pending cleanup or a changed account must be settled first.
    locked: !!b.cleanup || !!b.contextChanged,
  }));
  const [draft, setDraft] = useState(() => new Map(rows.map((r) => [r.target, r.original])));
  // A row needs sending when its value moved, or when it holds an override that now matches shared config and must be dropped.
  const changed = rows.filter((r) => {
    const value = draft.get(r.target);
    return value !== r.original || (r.local && value === r.shared);
  });
  const save = () =>
    void onSave(changed.map((r) => ({ target: r.target, selected: !!draft.get(r.target) }))).then(
      (ok) => ok && onClose(),
    );
  return (
    <DialogShell
      open
      onClose={onClose}
      ariaLabel={t('plugins.local.title', { name })}
      maxWidth="xl"
      padding="none"
      preventClose={busy}
    >
      <DialogHeader
        title={t('plugins.local.title', { name })}
        subtitle={t('plugins.local.help')}
        onClose={onClose}
      />
      <div className="db overflow-y-auto">
        <div className="ss-list !shadow-none">
          {rows.map((r) => {
            const label = labels[r.target]?.label ?? r.target;
            const value = !!draft.get(r.target);
            return (
              <div key={r.target} className="ss-r">
                <AgentTile target={r.target} />
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="flex items-center gap-2">
                    <span className="truncate font-semibold">{label}</span>
                    {value !== r.shared && <LocalTag />}
                  </span>
                  <span className="text-xs text-ink-3">
                    {t(r.shared ? 'plugins.local.othersOn' : 'plugins.local.othersOff')}
                  </span>
                </span>
                {value !== r.shared && !r.locked && (
                  <Button
                    variant="ghost"
                    size="sm"
                    title={t('plugins.local.restoreHint')}
                    onClick={() => setDraft(new Map(draft).set(r.target, r.shared))}
                  >
                    {t('plugins.local.restore')}
                  </Button>
                )}
                <Switch
                  checked={value}
                  disabled={busy || r.locked}
                  aria-label={label}
                  onChange={(on) => setDraft(new Map(draft).set(r.target, on))}
                />
              </div>
            );
          })}
        </div>
      </div>
      <div className="df">
        {failure && (
          <span role="alert" className="mr-auto min-w-0 text-[13px] text-bad">
            {failure}
          </span>
        )}
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button disabled={busy || changed.length === 0} onClick={save}>
          {t('common.save')}
        </Button>
      </div>
    </DialogShell>
  );
}
