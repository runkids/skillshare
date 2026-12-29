import type { CSSProperties } from 'react';
import { Check, Download, Folder, Github, RefreshCw } from 'lucide-react';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { BigFolder, Hand, Line, Thing, World, type Shot, type Spot } from './Stage';

/*
 * 1 typing  2 hand to the button  3 press  4 the repo opens  5 its skills fly to the folder
 * 6 the folder closes  7 hand to Sync  8 press  9 the whole view, lines  10 every tool has them  11 end
 */
const SKILLS = ['code-review', 'pdf', 'release'];
const TOOLS = [
  { target: 'claude', name: 'Claude' },
  { target: 'codex', name: 'Codex' },
  { target: 'cursor', name: 'Cursor' },
];

const WIDE = {
  folder: [540, 0] as Spot,
  tools: [
    [1080, -150],
    [1080, 0],
    [1080, 150],
  ] as Spot[],
  fly: (i: number) => `M0 ${(i - 1) * 46 + 22}C150 -210 420 -230 540 -34`,
  lines: ['M664 0C800 0 780 -150 950 -150', 'M664 0H950', 'M664 0C800 0 780 150 950 150'],
  shots: {
    ask: { at: [0, 0], zoom: 1.6 },
    repo: { at: [30, 0], zoom: 1.5 },
    fly: { at: [330, -30], zoom: 1.15 },
    source: { at: [540, 40], zoom: 1.55 },
    all: { at: [530, 0], zoom: 0.8, lean: 14 },
  } satisfies Record<string, Shot>,
};
const TALL = {
  folder: [0, 330] as Spot,
  tools: [
    [-138, 660],
    [0, 660],
    [138, 660],
  ] as Spot[],
  fly: (i: number) => `M0 ${(i - 1) * 46 + 22}C190 40 170 190 0 296`,
  lines: ['M0 420C0 520 -138 500 -138 598', 'M0 420V598', 'M0 420C0 520 138 500 138 598'],
  shots: {
    ask: { at: [0, 0], zoom: 1.05 },
    repo: { at: [0, 0], zoom: 1.1 },
    fly: { at: [0, 190], zoom: 0.95 },
    source: { at: [0, 360], zoom: 1.15 },
    all: { at: [0, 320], zoom: 0.72, lean: 8 },
  } satisfies Record<string, Shot>,
};

/** A repo goes into the source folder, and a sync takes it to every tool. */
export default function InstallClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useT();
  const set = tall ? TALL : WIDE;
  const { shots, folder } = set;
  const shot =
    step < 4
      ? shots.ask
      : step < 5
        ? shots.repo
        : step < 6
          ? shots.fly
          : step < 9
            ? shots.source
            : shots.all;
  const sync: Spot = [folder[0], folder[1] + 128];
  return (
    <World shot={shot}>
      {set.lines.map((d, i) => (
        <Line key={d} d={d} on={step >= 9} delay={[0.5, 0.35, 0.6][i]} />
      ))}

      <Thing at={[0, 0]} on={step < 4} className="ss-film-ask">
        <span className="field">
          <Github size={18} />
          <span className={`typed ${step >= 1 ? 'on' : ''}`}>acme/skills</span>
        </span>
        <span className={`go ${step === 3 ? 'down' : ''}`}>
          <Download size={16} />
          {t('resources.install')}
        </span>
      </Thing>

      <Thing at={[0, 0]} on={step >= 4} className="ss-repo">
        <b>
          <Github size={17} />
          acme/skills
        </b>
        {SKILLS.map((name) => (
          <span key={name}>
            <Folder size={16} />
            {name}
          </span>
        ))}
      </Thing>

      <Thing at={folder} on={step >= 5}>
        <BigFolder open={step === 5} name={t('settings.mode.demo.from')} />
      </Thing>
      {SKILLS.map((name, i) => (
        <span
          key={name}
          className={`ss-flyer ${step === 5 ? 'go' : step > 5 ? 'in' : ''}`}
          style={
            {
              offsetPath: `path('${set.fly(i)}')`,
              '--d': `${[0.35, 0.6, 0.78][i]}s`,
            } as CSSProperties
          }
        >
          <Folder size={16} />
          {name}
        </span>
      ))}

      <Thing at={sync} on={step >= 7} className={`ss-go ${step === 8 ? 'down' : ''}`}>
        <RefreshCw size={16} />
        {t('layout.nav.sync')}
      </Thing>

      {TOOLS.map(({ target, name }, i) => (
        <Thing
          key={target}
          at={set.tools[i]}
          on={step >= 9}
          className={`ss-tool ${tall ? 'tall' : ''}`}
        >
          <AgentTile target={target} />
          <b>{name}</b>
          <span
            className={`got ${step >= 10 ? 'on' : ''}`}
            style={{ transitionDelay: `${i * 0.09}s` }}
          >
            {SKILLS.map((skill) => (
              <Folder key={skill} size={15} />
            ))}
            <Check size={16} className="ok" />
          </span>
        </Thing>
      ))}

      <Hand
        at={
          step < 2
            ? [190, 130]
            : step < 6
              ? [158, 14]
              : step < 7
                ? [folder[0] + 150, folder[1] + 190]
                : [sync[0] + 26, sync[1] + 6]
        }
        on={step < 4 || step === 7 || step === 8}
        down={step === 3 || step === 8}
      />
    </World>
  );
}
