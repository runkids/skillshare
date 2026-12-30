import type { CSSProperties } from 'react';
import { useT } from '../../i18n';
import { Bit, FolderMark, Gap, Rail, Scene, Token } from '../explain/Explain';
import { useSteps } from '../explain/useSteps';

// Step n looks at row n - 1; the last step takes the highlight away.
const WAITS = [420, 420, 420, 420, 420, 700, 0];
const ROWS = [
  { name: 'my-project' },
  { name: 'app-a', git: true },
  { name: 'app-b', git: true },
  { name: 'docs' },
  { name: '.worktrees' },
  { name: 'login-fix', git: true, depth: 1 },
];
const HIDDEN = 4;

const has = (dirs: string[], dir: string) =>
  dirs.some(
    (d) =>
      (d
        .trim()
        .replace(/^\.[\\/]+/, '')
        .replace(/[\\/]+$/, '') || '.') === dir,
  );

// A folder added to the list only changes the rows from there on.
const from = (before: string, now: string) => (before[0] === now[0] ? HIDDEN : 0);

/** An example folder gone through the way `project add --scan` goes through the picked one. */
export default function ScanScene({ dirs }: { dirs: string[] }) {
  const t = useT();
  const top = has(dirs, '.');
  const hidden = has(dirs, '.worktrees');
  const { box, step, replay } = useSteps(WAITS, `${Number(top)}${Number(hidden)}`, from);
  const outcome = (i: number) => {
    if (i === 0) return { project: true };
    if (i === HIDDEN)
      return { note: t(hidden ? 'projects.scan.demo.inside' : 'projects.scan.demo.hidden') };
    if (i > HIDDEN) return hidden ? { project: true } : { note: t('projects.scan.demo.addFirst') };
    if (!top) return { note: t('projects.scan.demo.notHere') };
    return ROWS[i].git ? { project: true } : { note: t('projects.scan.demo.noGit') };
  };
  return (
    <Scene
      from={t('projects.scan.demo.from')}
      to={t('projects.scan.demo.to')}
      caption={t('projects.scan.toggle')}
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-scan">
        <span
          className={`bar ${step > 0 && step <= ROWS.length ? 'on' : ''}`}
          style={{ '--row': Math.min(Math.max(step, 1), ROWS.length) - 1 } as CSSProperties}
        />
        {ROWS.map(({ name, git, depth }, i) => {
          const seen = step > i;
          const { project = false, note } = outcome(i);
          return (
            <div key={name} className="ss-ex-cols line">
              <div className="side" style={{ '--depth': depth ?? 0 } as CSSProperties}>
                <FolderMark open={seen && (project || note === t('projects.scan.demo.inside'))} />
                <span className="n">{name}</span>
                {git && <span className={`ss-tag git ${seen && project ? 'inf' : ''}`}>.git</span>}
                {i === 0 && <span className="note">{t('projects.scan.demo.picked')}</span>}
              </div>
              <Gap>
                <Rail on={seen && project} y={16} />
                <Token go={step === i + 1 && project} there={seen && project} y={16} />
              </Gap>
              <div className="result">
                <Bit on={seen && project} delay={0.3}>
                  <span className="ss-ex-chip">{name}</span>
                </Bit>
                {note && (
                  <Bit on={seen} delay={0.12} from="below">
                    {note}
                  </Bit>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </Scene>
  );
}
