import { scalarText } from '../../lib/scalarText';
import { useState } from 'react';
import { TriangleAlert } from 'lucide-react';
import { api, ApiError } from '../../api/client';
import type { InstructionsWarning } from '../../api/client';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import type { SharedMode } from './instructionsView';
import { instructionsErrorMessage, locationFile, projectLocationFile } from './instructionsView';
import { ModeChoices, WayPictures } from './ReaderChoices';
import type { Way } from './readerDraft';
import { WAYS, newFileModes } from './readerDraft';

type Problem = { text: string; field?: 'folder' | 'file'; tone: 'bad' | 'warn' };

/** Puts a shared file in any folder, under its own name or another, and syncs it there. */
export default function AddLocationDialog({
  name,
  file,
  fileLinks,
  project = false,
  onClose,
  onAdded,
}: {
  name: string;
  /** The shared file's own name, e.g. AGENTS.md. */
  file: string;
  fileLinks: boolean;
  /** The folder is relative to the project root, and so is the file shown. */
  project?: boolean;
  onClose: () => void;
  onAdded: (path: string, warnings?: InstructionsWarning[]) => void;
}) {
  const t = useT();
  const [folder, setFolder] = useState('');
  const [as, setAs] = useState('');
  const [way, setWay] = useState<Way>('only');
  const [picked, setPicked] = useState<SharedMode | null>(null);
  const [saving, setSaving] = useState(false);
  const [problem, setProblem] = useState<Problem | null>(null);
  const title = t('instructions.locations.dialog.title');
  const target = project ? projectLocationFile(folder, as, file) : locationFile(folder, as, file);
  const targetName = as.trim() || file;
  // Until one is picked, the recommended mode follows the file name.
  const ways = newFileModes(targetName, fileLinks);
  const mode = picked ?? ways[way][0];
  const placeholder = project ? 'docs/ai' : '~/work/notes';
  // The folder goes by its last part, as in the list; `.` and `~` have none.
  const last = fileName((folder.trim() || placeholder).replace(/[\\/]+$/, ''));
  const who = /^[.~]*$/.test(last) ? targetName : last;

  const add = async () => {
    setSaving(true);
    setProblem(null);
    try {
      const res = await api.addInstructionLocation(name, {
        path: folder.trim(),
        mode,
        ...(as.trim() && { as: as.trim() }),
      });
      onAdded(target, res.warnings);
    } catch (err) {
      const code = err instanceof ApiError ? err.code : undefined;
      // The server names the held file by its path here, not by a target, so it gets its own sentence.
      const held =
        err instanceof ApiError && code === 'instructions_target_held'
          ? t('instructions.locations.held', {
              name: scalarText(err.params?.name),
              target: shortenHome(scalarText(err.params?.target)),
            })
          : null;
      setProblem({
        text: held ?? instructionsErrorMessage(err, t),
        field:
          code === 'instructions_location_directory' || code === 'instructions_invalid_file_name'
            ? 'file'
            : code === 'instructions_location_outside_project'
              ? 'folder'
              : undefined,
        tone:
          code === 'instructions_location_is_target' || code === 'instructions_location_exists'
            ? 'warn'
            : 'bad',
      });
      setSaving(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={saving}
      ariaLabel={title}
      className="!max-w-[640px]"
    >
      <DialogHeader
        title={title}
        subtitle={t(
          project
            ? 'instructions.locations.dialog.projectSubtitle'
            : 'instructions.locations.dialog.subtitle',
          { name, file },
        )}
        onClose={onClose}
        closeDisabled={saving}
      />
      <div className="db flex flex-col gap-4">
        <div className="grid grid-cols-2 gap-3.5">
          <div className="ss-fld">
            <label htmlFor="location-folder">{t('instructions.locations.dialog.folder')}</label>
            <span className={`ss-inp ${problem?.field === 'folder' ? 'err' : ''}`}>
              <input
                id="location-folder"
                className="font-mono"
                autoFocus
                value={folder}
                onChange={(e) => {
                  setFolder(e.target.value);
                  setProblem(null);
                }}
                placeholder={placeholder}
                disabled={saving}
                spellCheck={false}
                autoComplete="off"
                aria-invalid={problem?.field === 'folder' || undefined}
              />
            </span>
            <span className={`hp ${problem?.field === 'folder' ? 'text-bad' : ''}`}>
              {problem?.field === 'folder'
                ? problem.text
                : t(
                    project
                      ? 'instructions.locations.dialog.projectFolderHint'
                      : 'instructions.locations.dialog.folderHint',
                  )}
            </span>
          </div>
          <div className="ss-fld">
            <label htmlFor="location-as">{t('instructions.locations.dialog.fileName')}</label>
            <span className={`ss-inp ${problem?.field === 'file' ? 'err' : ''}`}>
              <input
                id="location-as"
                className="font-mono"
                value={as}
                onChange={(e) => {
                  setAs(e.target.value);
                  setProblem(null);
                }}
                placeholder={file}
                disabled={saving}
                spellCheck={false}
                autoComplete="off"
                aria-invalid={problem?.field === 'file' || undefined}
              />
            </span>
            <span className={`hp ${problem?.field === 'file' ? 'text-bad' : ''}`}>
              {problem?.field === 'file'
                ? problem.text
                : t('instructions.locations.dialog.fileNameHint', { file })}
            </span>
          </div>
        </div>

        <WayPictures
          label={targetName}
          name={name}
          ways={WAYS}
          way={way}
          busy={saving}
          onWay={(to) => {
            setWay(to);
            setPicked(null);
          }}
        />
        <ModeChoices
          name={name}
          who={who}
          path={targetName}
          folder
          inProject={project}
          fileLinks={fileLinks}
          modes={ways[way]}
          mode={mode}
          busy={saving}
          onMode={setPicked}
        />

        {problem && !problem.field && (
          <div className={`ss-note ${problem.tone}`} role="alert">
            <TriangleAlert size={16} />
            <span className="flex-1">{problem.text}</span>
          </div>
        )}
      </div>
      <div className="df">
        <span className="flex-1 text-[12.5px] text-ink-3">
          {project && (
            <span className="block">{t('instructions.locations.dialog.projectFooter')}</span>
          )}
          {way === 'only' && t('instructions.locations.dialog.backup')}
        </span>
        <Button variant="ghost" onClick={onClose} disabled={saving}>
          {t('common.cancel')}
        </Button>
        <Button variant="primary" onClick={add} loading={saving} disabled={!folder.trim()}>
          {t('instructions.locations.dialog.submit')}
        </Button>
      </div>
    </DialogShell>
  );
}
