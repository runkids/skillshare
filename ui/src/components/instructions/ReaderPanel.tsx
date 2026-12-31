import { Link } from 'react-router-dom';
import { TriangleAlert } from 'lucide-react';
import type {
  InstructionsMode,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import Button from '../Button';
import { Select } from '../Select';
import type { Reader } from './instructionsView';
import {
  labelNames,
  blockMode,
  hintText,
  isBehind,
  locationModeOptions,
  modeOptions,
  pickedMode,
  readerHint,
  readerNames,
  readerUse,
} from './instructionsView';

const LINE = '[border-top:var(--sep)]';

/** What can be done with one label. Each opens a dialog that shows what it does first. */
export type ReaderActions = {
  onMode: (reader: Reader, mode: InstructionsMode) => void;
  onSync: (reader: Reader) => void;
  onResolve: (reader: Reader, action: 'collect' | 'reapply') => void;
  /** Shows the file as the target reads it. */
  onPeek: (reader: Reader) => void;
  onStop: (reader: Reader) => void;
};

/** What opens under a label: whose file it is, how it gets the shared one, and how to stop that. */
export default function ReaderPanel({
  reader,
  file,
  fileLinks,
  busy,
  onMode,
  onSync,
  onResolve,
  onPeek,
  onStop,
}: ReaderActions & {
  reader: Reader;
  file: SharedInstructionsFile;
  fileLinks: boolean;
  busy: boolean;
}) {
  const t = useT();
  const { target, location } = reader;
  const name = file.name;
  const label = target ? readerNames(reader, t) : shortenHome(location.path);
  const path = target ? target.path : location.file;
  const { mode, status } = readerUse(reader, name);
  const block = blockMode(mode);
  const { problem, note } = readerHint(reader, file);
  const options = target
    ? modeOptions(target, fileLinks)
    : locationModeOptions(fileLinks, location.file);
  // A tool that is not a target has its file on the page of the target it follows.
  const page = (tg: SharedInstructionsTarget) =>
    tg.rider_of
      ? `/targets/${encodeURIComponent(tg.rider_of)}?tab=instructions&tool=${encodeURIComponent(tg.name)}`
      : `/targets/${encodeURIComponent(tg.name)}?tab=instructions`;

  return (
    <>
      <div className="flex flex-col gap-0.5 px-3.5 pt-3 pb-2.5">
        {target ? (
          <span className="flex flex-wrap gap-x-2.5 text-[14px] font-semibold">
            {[target, ...reader.riders].map((tg) => (
              <Link key={tg.name} to={page(tg)} className="hover:underline">
                {labelNames([tg], t)}
              </Link>
            ))}
          </span>
        ) : (
          <span className="font-mono text-[13px] font-semibold [overflow-wrap:anywhere]">
            {label}
          </span>
        )}
        <span className="truncate font-mono text-[12px] text-ink-3" title={path}>
          {shortenHome(path)}
        </span>
      </div>
      {(problem || status === 'modified') && (
        <div className={`flex flex-wrap items-center gap-2.5 px-3.5 py-3 text-[13px] ${LINE}`}>
          {[
            problem && hintText(problem, file, t),
            status === 'modified' &&
              t(block ? 'instructions.row.modifiedBlock' : 'instructions.row.modified', { name }),
          ].map(
            (text) =>
              text && (
                <span key={text} className="flex min-w-[180px] flex-1 gap-2 text-warn">
                  <TriangleAlert size={15} className="mt-0.5 shrink-0" aria-hidden="true" />
                  {text}
                </span>
              ),
          )}
          {isBehind(reader, name) && (
            <Button
              variant="primary"
              size="sm"
              disabled={busy}
              aria-label={t('instructions.row.syncLabel', { target: label })}
              onClick={() => onSync(reader)}
            >
              {t('extras.sync')}
            </Button>
          )}
          {status === 'modified' && (
            <span className="flex flex-wrap gap-2">
              {(['collect', 'reapply'] as const).map((action) => (
                <Button
                  key={action}
                  variant="secondary"
                  size="sm"
                  disabled={busy}
                  onClick={() => onResolve(reader, action)}
                >
                  {t(`instructions.resolve.${action}.item${block ? 'Block' : ''}`, { name })}
                </Button>
              ))}
            </span>
          )}
        </div>
      )}
      <div className={`flex items-center gap-3 px-3.5 py-3 ${LINE}`}>
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="text-[13px] font-semibold">{t('instructions.readers.how')}</span>
          {/* With a problem it does not get it that way; the line above says what is wrong. */}
          {!problem && (
            <span className="text-[12.5px] text-ink-2">
              {t(`instructions.row.how.${pickedMode(mode)}`)}
            </span>
          )}
        </span>
        <Select
          size="sm"
          align="end"
          className="w-[104px] shrink-0 font-mono"
          ariaLabel={t('instructions.mode.label', { target: label, name })}
          value={pickedMode(mode)}
          disabled={busy}
          onChange={(m) => {
            if (m !== pickedMode(mode)) onMode(reader, m as InstructionsMode);
          }}
          options={options.map((o) => ({
            value: o.mode,
            label: o.mode,
            note: o.isDefault ? t('instructions.mode.default') : undefined,
            disabled: Boolean(o.blocked),
            description: o.blocked
              ? t(`instructions.mode.blocked.${o.blocked}`, { target: target?.no_import ?? label })
              : t(`instructions.mode.${o.mode}`, { name, file: fileName(path) }),
          }))}
        />
      </div>
      {(note || target?.rider_of || (!fileLinks && pickedMode(mode) === 'copy')) && (
        <div className="flex flex-col gap-1.5 px-3.5 pb-3 text-[12.5px] text-ink-2">
          {note && <span>{hintText(note, file, t)}</span>}
          {target?.rider_of && (
            <span>{t('instructions.hint.riderOf', { name: target.rider_of })}</span>
          )}
          {!fileLinks && pickedMode(mode) === 'copy' && (
            <span>{t('instructions.fileLinks.tooltip')}</span>
          )}
        </div>
      )}
      <div className={`flex gap-1.5 p-1.5 ${LINE}`}>
        {target && !target.rider_of && (
          <Button variant="ghost" size="sm" className="flex-1" onClick={() => onPeek(reader)}>
            {t('instructions.readers.peek')}
          </Button>
        )}
        <Button
          variant="ghost"
          size="sm"
          className="flex-1 !text-bad"
          disabled={busy}
          onClick={() => onStop(reader)}
        >
          {t('instructions.readers.stop')}
        </Button>
      </div>
    </>
  );
}
