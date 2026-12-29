import type { CSSProperties, ReactNode } from 'react';
import { Archive, FileText, Folder } from 'lucide-react';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import { Bit, Card, FolderMark, Gap, OnLine, Rail, Row, Scene, Token } from '../explain/Explain';
import { useSteps } from '../explain/useSteps';

// 1: it crosses (merge and copy: what was there is backed up)  2: how the target ends up
const WAITS = [720, 0];
// 3: flatten takes a file out of its folder
const FLAT = [720, 900, 0];
/** Only flatten was switched: it goes on from the files as they are. */
const goOn = (before: string, now: string) =>
  before.split(' ')[0] === now.split(' ')[0] ? WAITS.length : 0;

const line = (n: number) => ({ '--n': n }) as CSSProperties;

/** What one mode does to a file a tool already has. */
export function FileScene({ mode }: { mode: string }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const { box, step, replay } = useSteps(WAITS, mode);
  const here = step >= 2;
  const whole = mode === 'merge' || mode === 'copy';
  const shift = !here ? 0 : mode === 'import' ? 1 : mode === 'prepend' ? 2 : 0;
  const shared = [t('extras.demo.shared1'), t('extras.demo.shared2')];
  const own = [t('extras.demo.own1'), t('extras.demo.own2')];
  // The shared lines, at the top of the target or below the lines it has.
  const written = (from: number, on: boolean): ReactNode =>
    shared.map((text, i) => (
      <span key={`${from}${text}`} style={line(from + i)}>
        <Bit on={on} delay={i * 0.08}>
          <span className="line">{text}</span>
        </Bit>
      </span>
    ));
  return (
    <Scene
      from={t('extras.demo.source')}
      to={t('extras.demo.after')}
      caption={t(`extras.demo.file.${mode}`)}
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-cols">
        <Card className="self-start" icon={<FileText size={14} />} name="CONVENTIONS.md">
          <div className="ss-ex-lines">
            {shared.map((text, i) => (
              <span key={text} className="line" style={line(i)}>
                {text}
              </span>
            ))}
          </div>
        </Card>
        <Gap>
          <Rail on={mode === 'merge' && step >= 1} y={48} />
          <Token go={step === 1} there={here} y={48}>
            <FileText size={14} />
          </Token>
          <OnLine y={104}>
            <Bit on={whole && step >= 1} from="right" delay={0.1}>
              <span className="ss-ex-pill set-aside">
                <Archive size={12} />
                {t('extras.demo.backedUp')}
              </span>
            </Bit>
          </OnLine>
        </Gap>
        <Card
          icon={<FileText size={14} />}
          name={isProjectMode ? 'CLAUDE.md' : '~/.claude/CLAUDE.md'}
          end={
            <>
              <Bit on={here && mode === 'merge'} from="below" delay={0.12}>
                <span className="ss-tag inf">{t('settings.mode.demo.link')}</span>
              </Bit>
              <Bit on={here && mode === 'copy'} from="below" delay={0.12}>
                <span className="ss-tag">{t('settings.mode.demo.copy')}</span>
              </Bit>
            </>
          }
        >
          <div className="ss-ex-lines long">
            {written(0, here && (whole || mode === 'prepend'))}
            {written(2, here && mode === 'append')}
            <span style={line(0)}>
              <Bit on={here && mode === 'import'}>
                <span className="line font-mono">
                  {isProjectMode ? '@.skillshare/…/CONVENTIONS.md' : '@~/.config/…/CONVENTIONS.md'}
                </span>
              </Bit>
            </span>
            {own.map((text, i) => (
              <span
                key={text}
                className={`own-at ${shift ? 'moved' : ''} ${whole && step >= 1 ? 'gone' : ''}`}
                style={{ ...line(i), '--shift': shift } as CSSProperties}
              >
                <span className="line own">{text}</span>
              </span>
            ))}
          </div>
        </Card>
      </div>
    </Scene>
  );
}

/** Where a folder's files go: into their subfolders, or all at the top with flatten. */
export function FolderScene({
  mode,
  flatten,
  extension,
}: {
  mode: string;
  flatten: boolean;
  extension: boolean;
}) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const whole = mode === 'symlink';
  const flat = flatten && !whole;
  const { box, step, replay } = useSteps(flat ? FLAT : WAITS, `${mode} ${flat}`, goOn);
  const here = step >= 2;
  const out = flat && step >= 3;
  // A link stays joined to its source; a copy does not.
  const linked = !whole && mode !== 'copy' && here;
  // An extension writes its own kind of file, .toml for one, and the dialog does not know which.
  const ending = extension ? '' : '.md';
  const file = <FileText size={14} />;
  const moved = <FileText size={14} className="text-accent" />;
  const how = whole ? undefined : (
    <span className="text-ink-3">
      {t(mode === 'copy' ? 'settings.mode.demo.copy' : 'settings.mode.demo.link')}
    </span>
  );
  return (
    <Scene
      from={t('extras.demo.source')}
      to={t('extras.demo.after')}
      caption={
        whole
          ? t('extras.demo.folder.symlink')
          : [extension && 'extras.hint.extension', flat && 'extras.demo.folder.flat']
              .filter((key) => key !== false)
              .map((key) => t(key))
              .join(' ') || t('extras.demo.folder.nested')
      }
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-cols">
        <Card icon={<FolderMark open={step >= 1} />} name="rules">
          <Row icon={file} name="style.md" />
          <Row icon={<FolderMark open />} name="team" />
          <div className="pl-5">
            <Row icon={moved} name="naming.md" />
          </div>
        </Card>
        <Gap>
          <Rail on={whole && step >= 1} y={17} />
          <Rail on={linked} y={48} />
          <Rail on={linked && !out} y={102} />
          <svg
            className={`ss-ex-slant ${linked && out ? 'on' : ''}`}
            viewBox="0 0 100 27"
            preserveAspectRatio="none"
          >
            <path d="M0 27 C 50 27, 50 0, 100 0" vectorEffect="non-scaling-stroke" />
          </svg>
          <Token go={!whole && step === 1} there={!whole && here} y={48}>
            {file}
          </Token>
          <Token go={!whole && step === 1} there={!whole && here} y={102} delay={0.1}>
            {moved}
          </Token>
          <Token go={whole && step === 1} there={whole && here} y={17}>
            <Folder size={14} />
          </Token>
        </Gap>
        <Card
          icon={<FolderMark open={here} />}
          name={isProjectMode ? '.claude/rules' : '~/.claude/rules'}
          end={
            <Bit on={whole && here} from="below" delay={0.12}>
              <span className="ss-tag inf">{t('settings.mode.demo.link')}</span>
            </Bit>
          }
        >
          <Bit on={here}>
            <Row icon={file} name={`style${ending}`} end={how} />
          </Bit>
          <Bit on={here && !out} delay={flat ? 0 : 0.08}>
            <Row icon={<FolderMark open />} name="team" />
          </Bit>
          <Bit on={here} delay={0.08}>
            <div className={`ss-ex-row lift ${out ? 'out' : ''}`}>
              <span className="mark">{moved}</span>
              <span className="n">naming{ending}</span>
              <Bit on={out} from="still" delay={0.25} className="was">
                team/
              </Bit>
              {how && <span className="ss-ex-end">{how}</span>}
            </div>
          </Bit>
        </Card>
      </div>
    </Scene>
  );
}
