import type { CSSProperties } from 'react';
import { CircleCheck, Plug, Puzzle, Webhook } from 'lucide-react';
import AgentTile from '../AgentTile';
import { Bit, Gap, Rail } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

// 1: the tape goes and the box opens  2: what is in it stands up, each named as it comes
// 3: all of it goes into each tool
const WAITS = [430, 1000, 0];
const ITEMS = [
  {
    icon: Puzzle,
    name: 'code-review',
    kind: 'Skill',
    x: 38,
    fan: 'translate(-4px, -26px) rotate(-9deg)',
  },
  { icon: Plug, name: 'github', kind: 'MCP', x: 56.5, fan: 'translate(0px, -34px)' },
  {
    icon: Webhook,
    name: 'run-tests',
    kind: 'Hook',
    x: 75,
    fan: 'translate(4px, -26px) rotate(9deg)',
  },
];
const TOOLS = [
  { target: 'claude', name: 'Claude' },
  { target: 'codex', name: 'Codex' },
];

/**
 * A flap turns about its edge. Its plane is not the picture's, so each one is brought to a plain
 * square, folded over there, and put back; `open` is that fold.
 */
const flap = (put: string, back: string, open: string) => ({
  shut: `matrix(${put}) skewX(0deg) scaleY(1) matrix(${back})`,
  open: `matrix(${put}) ${open} matrix(${back})`,
});
const FLAPS = {
  farLeft: flap(
    '48,-22,24,11,22,76',
    '0.01042,0.02083,-0.02273,0.04545,1.49811,-3.91288',
    'skewX(-12.38775deg) scaleY(-1.26326)',
  ),
  farRight: flap(
    '48,22,-24,11,70,54',
    '0.01042,-0.02083,0.02273,0.04545,-1.95644,-0.99621',
    'skewX(12.38775deg) scaleY(-1.26326)',
  ),
  nearLeft: flap(
    '48,22,24,-11,22,76',
    '0.01042,0.02083,0.02273,-0.04545,-1.95644,2.99621',
    'skewX(-11.97178deg) scaleY(-1.08523)',
  ),
  nearRight: flap(
    '48,-22,-24,-11,70,98',
    '0.01042,-0.02083,-0.02273,-0.04545,1.49811,5.91288',
    'skewX(11.97178deg) scaleY(-1.08523)',
  ),
};

/** A carton seen from a corner: far flaps and inside, what stands in it, then near sides and flaps. */
export function Box({ open, out }: { open: boolean; out: boolean }) {
  const lid = (which: keyof typeof FLAPS, d: string, face: string, late = false) => (
    <path
      className={`flap ${face}`}
      d={d}
      style={
        {
          transform: FLAPS[which][open ? 'open' : 'shut'],
          '--d': late ? '0.07s' : '0s',
        } as CSSProperties
      }
    />
  );
  const sheet = (i: number) => {
    const { icon: Icon, x, fan } = ITEMS[i];
    return (
      <g
        key={x}
        className={`sheet ${out ? 'up' : ''}`}
        style={{ '--fan': fan, '--d': `${i * 0.16}s` } as CSSProperties}
      >
        <rect x={x} y={62} width={27} height={i === 1 ? 76 : 64} rx={3.5} />
        <Icon x={x + 6.5} y={68} size={14} />
      </g>
    );
  };
  return (
    <svg
      className={`ss-ex-box ${open ? 'open' : ''}`}
      width={140}
      height={142}
      viewBox="0 0 140 142"
    >
      {lid('farLeft', 'M22 76 L70 54 L94 65 L46 87z', 'face')}
      {lid('farRight', 'M70 54 L118 76 L94 87 L46 65z', 'side')}
      <path className="side" d="M22 76 L70 54 L118 76 L70 98z" />
      <path className="shade" d="M22 76 L70 54 L118 76 L70 98z" />
      {[0, 2, 1].map(sheet)}
      <path className="face" d="M22 76 L70 98 L70 140 L22 118z" />
      <path className="side" d="M70 98 L118 76 L118 118 L70 140z" />
      {lid('nearLeft', 'M22 76 L70 98 L94 87 L46 65z', 'top', true)}
      {lid('nearRight', 'M70 98 L118 76 L94 65 L46 87z', 'face', true)}
      <path className="lid top" d="M22 76 L70 54 L94 65 L46 87z" />
      <g className="tape" strokeWidth={1.25}>
        <path className="side" d="M41.68 85.02 L50.32 88.98 L98.32 66.98 L89.68 63.02z" />
        <path className="side" d="M41.68 85.02 L50.32 88.98 L50.32 99.98 L41.68 96.02z" />
      </g>
    </svg>
  );
}

/** One plugin holds skills, MCPs and hooks, and goes whole into every tool picked for it. */
export default function PluginPicture() {
  const { box, step, replay } = useSteps(WAITS);
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-kit">
        <div className="flex flex-col items-center">
          <Box open={step >= 1} out={step >= 2} />
          <span className="font-mono text-[12.5px] font-semibold text-ink">review-kit</span>
        </div>
        <div className="items">
          {ITEMS.map(({ icon: Icon, name, kind }, i) => (
            <Bit key={name} on={step >= 2} delay={0.18 + i * 0.16}>
              <span className="ss-ex-card item">
                <Icon size={16} />
                <span className="truncate font-mono text-ink">{name}</span>
                <span className="ml-auto text-[12px] text-ink-3">{kind}</span>
              </span>
            </Bit>
          ))}
        </div>
        <Gap>
          <Bit on={step >= 3} from="still" className="bracket" />
          <Rail on={step >= 3} y={48} delay={0.1} />
          <Rail on={step >= 3} y={102} delay={0.22} />
        </Gap>
        <div className="tools">
          {TOOLS.map(({ target, name }, i) => (
            <div key={target} className="ss-ex-card item">
              <AgentTile target={target} />
              <span className="font-semibold text-ink">{name}</span>
              <Bit on={step >= 3} from="small" delay={0.4 + i * 0.12} className="ml-auto text-ok">
                <CircleCheck size={16} />
              </Bit>
            </div>
          ))}
        </div>
      </div>
    </PagePicture>
  );
}
