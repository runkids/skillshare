import { FileText, RefreshCw } from 'lucide-react';
import AgentTile from '../AgentTile';
import { BigFolder, Flyer, Hand, Line, Thing, World, type Spot } from './Stage';
import { shotAt } from './places';
import { useWords } from './useWords';

const EXTRAS = [
  { name: 'commands', files: ['review.md', 'ship.md'] },
  { name: 'rules', files: ['style.md', 'tests.md'] },
];
const TOOLS = [
  { target: 'claude', name: 'Claude', gets: ['commands', 'rules'] },
  { target: 'opencode', name: 'OpenCode', gets: ['commands'] },
];

/*
 * Folders other than skills, each going to the tools picked for it.
 * 1 commands opens, files in  2 rules, files in  3 the tools  4 hand to Sync  5 press  6 commands to both
 * 7 rules to one  8 end
 */
export default function ExtrasClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const folders: Spot[] = tall
    ? [
        [-125, 0],
        [125, 0],
      ]
    : [
        [0, -120],
        [0, 120],
      ];
  const tools: Spot[] = tall
    ? [
        [-125, 330],
        [125, 330],
      ]
    : [
        [560, -120],
        [560, 120],
      ];
  const sync: Spot = tall ? [0, 446] : [0, 262];
  const link = ([x, y]: Spot, [a, b]: Spot) =>
    tall
      ? `M${x} 90C${x} 190 ${a} 160 ${a} ${b - 76}`
      : `M124 ${y}C270 ${y} 290 ${b} ${a - 132} ${b}`;
  const one = (i: number) => ({
    at: tall ? ([0, 0] as Spot) : folders[i],
    zoom: tall ? 0.8 : 1.5,
  });
  return (
    <World
      shot={shotAt(step, [
        [0, one(0)],
        [2, one(1)],
        [3, tall ? { at: [0, 190], zoom: 0.76 } : { at: [280, 40], zoom: 0.88, lean: 8 }],
      ])}
    >
      <Line d={link(folders[0], tools[0])} on={step >= 6} />
      <Line d={link(folders[0], tools[1])} on={step >= 6} delay={0.15} />
      <Line d={link(folders[1], tools[0])} on={step >= 7} />
      {EXTRAS.map(({ name }, i) => (
        <Thing key={name} at={folders[i]} on={step >= i}>
          <BigFolder open={step === i + 1} name={name} />
        </Thing>
      ))}
      {EXTRAS.flatMap(({ files }, i) =>
        files.map((file, n) => (
          <Flyer
            key={file}
            go={step === i + 1}
            delay={n * 0.3}
            path={`M${folders[i][0] + (n ? 90 : -90)} ${folders[i][1] - 190}Q${folders[i][0]} ${folders[i][1] - 170} ${folders[i][0]} ${folders[i][1] - 20}`}
          >
            <FileText size={16} />
            {file}
          </Flyer>
        )),
      )}
      {TOOLS.map(({ target, name, gets }, i) => (
        <Thing key={target} at={tools[i]} on={step >= 3} className="ss-file small">
          <div>
            <AgentTile target={target} />
            <b>{name}</b>
          </div>
          {EXTRAS.map((extra, n) => (
            <span
              key={extra.name}
              className={`ss-wrote ${gets.includes(extra.name) ? 'code' : 'out'} ${step >= 6 + n ? 'on' : ''}`}
              style={{ transitionDelay: '0.45s' }}
            >
              {gets.includes(extra.name) ? `+ ${extra.name}` : t('guide.demo.notPicked')}
            </span>
          ))}
        </Thing>
      ))}
      <Thing at={sync} on={step >= 3} className={`ss-go ${step === 5 ? 'down' : ''}`}>
        <RefreshCw size={16} />
        {t('layout.nav.sync')}
      </Thing>
      <Hand at={[sync[0] + 28, sync[1] + 8]} on={step === 4 || step === 5} down={step === 5} />
    </World>
  );
}
