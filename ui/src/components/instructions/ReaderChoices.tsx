import type { ReactNode } from 'react';
import { FileText, RotateCcw } from 'lucide-react';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { useSteps } from '../explain/useSteps';
import { Lines } from './ReaderFilePicture';
import type { Way } from './readerDraft';
import type { SharedMode } from './instructionsView';
import { dropsLinks } from './instructionsView';

// Nothing yet; the line in the shared file and where it is linked; 同步 is pressed; the line in the copy.
const WAITS = [350, 1000, 180, 1] as const;

/** Two small files: a new line in the shared one turns up in the other at once, or after a sync. */
function Pass({
  name,
  who,
  logo,
  direct,
  step,
}: {
  name: string;
  who: string;
  logo?: string;
  direct: boolean;
  step: number;
}) {
  const t = useT();
  const sheet = (head: ReactNode, on: boolean) => (
    <span className="ss-leaf">
      <b>{head}</b>
      <Lines widths={[88, 64]} />
      <i className={`new ${on ? 'on' : ''}`} style={{ width: '78%' }} />
    </span>
  );
  const rail = <span className={`rail ${direct ? '' : 'copy'}`} />;
  return (
    <span className="ss-pass" dir="ltr" aria-hidden="true">
      {sheet(name, step >= 2)}
      {rail}
      {!direct && (
        <>
          <span className={`go ${step === 3 ? 'down' : ''}`}>{t('extras.sync')}</span>
          {rail}
        </>
      )}
      {sheet(
        <>
          {logo ? (
            <AgentTile target={logo} size="sm" className="!h-[18px] !w-[18px]" />
          ) : (
            <FileText size={12} className="shrink-0" />
          )}
          {who}
        </>,
        step >= (direct ? 2 : 4),
      )}
    </span>
  );
}

/** When a change to the shared file arrives, in words for each mode, beside one picture of the picked
 *  one. It plays once it is on screen and with each other mode. A part of its own, so it is there from
 *  its first render, as `useSteps` needs. */
function Changes({
  title,
  hint,
  mode,
  picture,
  children,
}: {
  title: string;
  hint: string;
  mode: SharedMode;
  picture: (step: number) => ReactNode;
  children: ReactNode;
}) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS, mode);
  return (
    <section ref={box}>
      <h3 className="mb-1.5 flex flex-wrap items-center gap-x-2.5 text-[13px] font-semibold">
        <span>{title}</span>
        {hint && <span className="font-normal text-ink-2">{hint}</span>}
        <span className="flex-1" />
        <button type="button" className="ss-ex-replay !h-6 !px-0 !font-normal" onClick={replay}>
          <RotateCcw size={12} aria-hidden="true" />
          {t('instructions.who.again')}
        </button>
      </h3>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-3">
        <div className="min-w-0 flex-[1_1_260px]">{children}</div>
        <div className="min-w-0 flex-[0_1_250px]">{picture(step)}</div>
      </div>
    </section>
  );
}

/** Where the shared content goes in a file, as one picture for each place. */
export function WayPictures({
  label,
  name,
  ways,
  way,
  busy,
  onWay,
}: {
  label: string;
  name: string;
  ways: Way[];
  way: Way;
  busy: boolean;
  onWay: (way: Way) => void;
}) {
  const t = useT();
  return (
    <div role="radiogroup" aria-label={label} className="-mx-2.5 flex gap-1.5">
      {ways.map((w) => (
        <button
          key={w}
          type="button"
          role="radio"
          aria-checked={way === w}
          disabled={busy}
          className="ss-way flex-1"
          onClick={() => way !== w && onWay(w)}
        >
          <span className="pic" dir="ltr" aria-hidden="true">
            {w === 'end' && (
              <span className="rest own">
                <Lines widths={[82, 60]} />
              </span>
            )}
            <span className={w === 'only' ? 'rest' : ''}>
              {name}
              <Lines widths={w === 'only' ? [80, 62, 74, 50] : [70]} />
            </span>
            {w === 'top' && (
              <span className="rest own">
                <Lines widths={[82, 60, 72]} />
              </span>
            )}
          </span>
          <span className="flex items-center gap-2 text-[13px] font-semibold">
            <span className={`ss-chk rad ${way === w ? 'on' : ''}`} aria-hidden="true" />
            <span className="min-w-0 [overflow-wrap:anywhere]">
              {t(`instructions.who.way.${w}`, { name })}
            </span>
          </span>
        </button>
      ))}
    </div>
  );
}

/** How a file gets the shared content, by what happens when that changes. The first mode is the
 *  recommended one; a single mode is only described. */
export function ModeChoices({
  name,
  who,
  logo,
  path,
  folder,
  inProject = false,
  fileLinks,
  modes,
  mode,
  busy,
  onMode,
}: {
  name: string;
  /** What reads the file, and its logo when it is a target. */
  who: string;
  logo?: string;
  path: string;
  /** The file is in a folder, where nothing says which tool reads it. */
  folder: boolean;
  /** Links in a project stay inside it, and Goose follows those. */
  inProject?: boolean;
  fileLinks: boolean;
  modes: SharedMode[];
  mode: SharedMode;
  busy: boolean;
  onMode: (mode: SharedMode) => void;
}) {
  const t = useT();
  const direct = (m: SharedMode) => m === 'symlink' || m === 'import';
  const why = (m: SharedMode) => {
    if (m === 'symlink')
      return dropsLinks(path) && !inProject ? t('instructions.warning.goose_link') : '';
    if (m === 'import') return folder ? t('instructions.who.why.import') : '';
    if (m === 'copy')
      return !fileLinks
        ? t('instructions.fileLinks.tooltip')
        : modes.length > 1 && !dropsLinks(path)
          ? t('instructions.who.why.copy', { target: who })
          : '';
    return modes.length > 1 && modes[0] !== m ? t('instructions.who.why.write') : '';
  };
  const says = (m: SharedMode) => (
    <span className="text-[13px] leading-5">
      {t(`instructions.who.${direct(m) ? 'now' : 'later'}`, { name, target: who })}
      {why(m) && <span className="block text-ink-2">{why(m)}</span>}
    </span>
  );
  const after = t('instructions.who.after', { name });
  return (
    <Changes
      title={after}
      hint={modes.length > 1 ? t('instructions.who.unsure') : ''}
      mode={mode}
      picture={(step) => (
        <Pass name={name} who={who} logo={logo} direct={direct(mode)} step={step} />
      )}
    >
      {modes.length > 1 ? (
        <div role="radiogroup" aria-label={after} className="-ms-2.5 flex flex-col gap-1.5">
          {modes.map((m, i) => (
            <button
              key={m}
              type="button"
              role="radio"
              aria-checked={mode === m}
              disabled={busy}
              className="ss-way !flex-row"
              onClick={() => onMode(m)}
            >
              <span className={`ss-chk rad ${mode === m ? 'on' : ''}`} aria-hidden="true" />
              <span className="min-w-0 flex-1">
                <span className="flex items-center gap-2">
                  <span className="font-mono text-[13px] font-semibold">{m}</span>
                  {i === 0 && (
                    <span className="ss-tag ok">{t('instructions.convert.recommended')}</span>
                  )}
                </span>
                {says(m)}
              </span>
            </button>
          ))}
        </div>
      ) : (
        <>
          <span className="block font-mono text-[13px] font-semibold">{mode}</span>
          {says(mode)}
        </>
      )}
    </Changes>
  );
}
