import { useState } from 'react';
import { Folder, TriangleAlert } from 'lucide-react';
import { api } from '../../api/client';
import type { InstructionLocation, InstructionsMode, InstructionsWarning } from '../../api/client';
import Button from '../Button';
import RevealList from '../RevealList';
import { Select } from '../Select';
import { useToast } from '../Toast';
import { useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import ModeDialog from './ModeDialog';
import type { ModeChange } from './ModeDialog';
import RestorePreviewDialog from './RestorePreviewDialog';
import type { LocationHint } from './instructionsView';
import {
  blockMode,
  locationHint,
  locationLabel,
  locationModeOptions,
  pickedMode,
  statusLabel,
  statusTone,
} from './instructionsView';

/**
 * The rows of a shared file's other locations: mode, status, removal after a restore
 * preview, and collect or reapply for an edited file. The caller wraps them in a list.
 */
export default function LocationRows({
  name,
  locations,
  fileLinks,
  busy,
  project = false,
  act,
  warn,
  onResolve,
  onSync,
}: {
  name: string;
  locations: InstructionLocation[];
  fileLinks: boolean;
  busy: boolean;
  /** Paths are shown relative to the project root. */
  project?: boolean;
  /** Runs one change with the caller busy, reporting failures and refetching afterwards. */
  act: (fn: () => Promise<void>) => Promise<void>;
  warn: (warnings?: InstructionsWarning[]) => void;
  /** Asks before collecting an edited location into the shared file, or overwriting it; block when only its content block is touched. */
  onResolve: (label: string, path: string, action: 'collect' | 'reapply', block: boolean) => void;
  /** Reviews the sync of one location that is behind. */
  onSync: (location: InstructionLocation) => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const [removing, setRemoving] = useState<InstructionLocation | null>(null);
  const [modeChange, setModeChange] = useState<ModeChange | null>(null);

  const remove = (l: InstructionLocation) =>
    act(async () => {
      warn((await api.removeInstructionLocation(name, l.path)).warnings);
      toast(
        t('instructions.locations.removed', { path: locationLabel(l, project), name }),
        'success',
      );
    });

  const hintText = (h: LocationHint | null, l: InstructionLocation) => {
    switch (h) {
      case 'folderLink':
        return t('instructions.hint.folderLink');
      case 'directory':
        return t('instructions.hint.directory');
      case 'noSource':
        return t('instructions.hint.noSource', { name });
      case 'notSynced':
        return t('instructions.locations.hint.notSynced');
      case 'drift':
        return t(blockMode(l.mode) ? 'instructions.row.driftBlock' : 'instructions.row.drift');
      case 'driftImport':
        return t('instructions.locations.hint.driftImport');
      case 'gooseLink':
        return t('instructions.warning.goose_link');
      // Nothing wrong: say how the file gets there. A note below says what happened to an edited one.
      default:
        return l.status === 'modified' ? '' : t(`instructions.row.how.${pickedMode(l.mode)}`);
    }
  };

  return (
    <>
      <RevealList items={locations} keyOf={(l) => l.path}>
        {(l) => {
          const hint = locationHint(l, project);
          const path = locationLabel(l, project);
          const text = hintText(hint, l);
          const behind = !l.reason && ['not synced', 'drift'].includes(l.status);
          return (
            <div className="ss-r !block !p-0">
              <div className="flex min-h-[64px] flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5">
                <span className="ss-at">
                  <Folder size={15} className="text-ink-3" />
                </span>
                <span className="flex min-w-0 flex-[1_1_220px] flex-col gap-0.5">
                  <span className="truncate font-mono text-[13px] font-semibold" title={l.file}>
                    {path}
                  </span>
                  {text && (
                    <span
                      className={`text-[12.5px] ${!hint || hint === 'import' ? 'text-ink-2' : 'text-warn'}`}
                    >
                      {text}
                    </span>
                  )}
                </span>
                <span className="ml-auto flex items-center gap-3">
                  {behind && (
                    <Button
                      variant="primary"
                      size="sm"
                      disabled={busy}
                      aria-label={t('instructions.row.syncLabel', { target: path })}
                      onClick={() => onSync(l)}
                    >
                      {t('extras.sync')}
                    </Button>
                  )}
                  {!behind && (
                    <span className={`ss-st shrink-0 ${statusTone(l.status)}`}>
                      {statusLabel(l.status, t)}
                    </span>
                  )}
                  <Select
                    size="sm"
                    align="end"
                    className="w-[104px] shrink-0 font-mono"
                    ariaLabel={t('instructions.mode.label', { target: path, name })}
                    value={pickedMode(l.mode)}
                    disabled={busy}
                    onChange={(m) => {
                      if (m !== pickedMode(l.mode))
                        setModeChange({
                          on: { path: l.path },
                          label: path,
                          file: l.file,
                          from: l.mode,
                          mode: m as InstructionsMode,
                        });
                    }}
                    options={locationModeOptions(fileLinks, l.file).map((o) => ({
                      value: o.mode,
                      label: o.mode,
                      note: o.isDefault ? t('instructions.mode.default') : undefined,
                      disabled: Boolean(o.blocked),
                      description: o.blocked
                        ? t(`instructions.mode.blocked.${o.blocked}`, { target: path })
                        : t(`instructions.mode.${o.mode}`, { name, file: fileName(l.file) }),
                    }))}
                  />
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={busy}
                    aria-label={t('instructions.locations.removeLabel', { path })}
                    onClick={() => setRemoving(l)}
                  >
                    {t('instructions.locations.remove')}
                  </Button>
                </span>
              </div>
              {l.status === 'modified' && (
                <div className="ss-note warn mx-4 mb-3 flex-wrap !items-center">
                  <TriangleAlert size={16} className="!mt-0" />
                  <span className="min-w-[200px] flex-1">
                    {t(
                      blockMode(l.mode)
                        ? 'instructions.row.modifiedBlock'
                        : 'instructions.row.modified',
                      { name },
                    )}
                  </span>
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={busy}
                    onClick={() => onResolve(path, l.path, 'collect', blockMode(l.mode))}
                  >
                    {t(
                      blockMode(l.mode)
                        ? 'instructions.resolve.collect.itemBlock'
                        : 'instructions.resolve.collect.item',
                      { name },
                    )}
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={busy}
                    onClick={() => onResolve(path, l.path, 'reapply', blockMode(l.mode))}
                  >
                    {t(
                      blockMode(l.mode)
                        ? 'instructions.resolve.reapply.itemBlock'
                        : 'instructions.resolve.reapply.item',
                      { name },
                    )}
                  </Button>
                </div>
              )}
            </div>
          );
        }}
      </RevealList>
      {modeChange && <ModeDialog name={name} {...modeChange} onClose={() => setModeChange(null)} />}
      {removing && (
        <RestorePreviewDialog
          name={name}
          target={removing.path}
          label={locationLabel(removing, project)}
          mode={removing.mode}
          busy={busy}
          onClose={() => setRemoving(null)}
          // Closed first: the refetch after removing would ask for the preview of a location that is gone.
          onConfirm={() => {
            setRemoving(null);
            void remove(removing);
          }}
        />
      )}
    </>
  );
}
