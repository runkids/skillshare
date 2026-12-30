import { Ban, Check, Flag, MessageSquare, Play, Terminal, Webhook, Wrench } from 'lucide-react';
import AgentTile from '../AgentTile';
import { Line, Thing, World, type Spot } from './Stage';
import { shotAt } from './places';
import { useWords } from './useWords';

const MOMENTS = [
  { event: 'sessionstart', icon: Play },
  { event: 'userpromptsubmit', icon: MessageSquare },
  { event: 'pretooluse', icon: Wrench },
  { event: 'posttooluse', icon: Check },
  { event: 'stop', icon: Flag },
];
const DOWN = [0, 110, 250, 510, 630];

/*
 * A conversation goes from moment to moment, and a hook runs at the one picked for it.
 * 1 a message  2 a tool is about to run  3 the hook runs  4 it stops the command
 * 5 the whole road, and the tools that have the hook  6 end
 */
export default function HooksClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const at = (i: number): Spot => (tall ? [0, DOWN[i]] : [i * 250, 0]);
  const reached = step < 5 ? Math.min(step, 2) : 4;
  const hook: Spot = tall ? [20, 372] : [500, 190];
  return (
    <World
      shot={shotAt(step, [
        [0, { at: at(0), zoom: 1.5 }],
        [1, { at: at(1), zoom: 1.5 }],
        [2, { at: tall ? [0, 290] : [500, 54], zoom: tall ? 1.05 : 1.35 }],
        [5, { at: tall ? [0, 345] : [500, 84], zoom: tall ? 0.8 : 0.9 }],
      ])}
    >
      {MOMENTS.slice(1).map(({ event }, i) => (
        <Line
          key={event}
          d={
            tall
              ? `M-88 ${DOWN[i] + 40}V${DOWN[i + 1] - 40}`
              : `M${i * 250 + 40} -18H${(i + 1) * 250 - 40}`
          }
          on={reached >= i + 1}
          delay={i === 3 ? 0.5 : 0}
        />
      ))}
      <Line d={tall ? 'M-88 292V320' : 'M500 62V126'} on={step >= 3} />
      {MOMENTS.map(({ event, icon: Icon }, i) => (
        <Thing
          key={event}
          at={at(i)}
          className={`ss-stop ${tall ? 'tall' : ''} ${reached >= i ? 'past' : ''} ${reached === i && step < 5 ? 'here' : ''}`}
        >
          <i>
            <Icon size={26} />
          </i>
          <b>{t(`hooks.timeline.moment.${event}`)}</b>
        </Thing>
      ))}
      <Thing
        at={tall ? [70, 180] : [500, -110]}
        on={step >= 2}
        className={`ss-act ${step >= 4 ? 'no' : ''}`}
      >
        {step >= 4 ? <Ban size={17} /> : <Terminal size={17} />}
        git push --force
      </Thing>
      <Thing at={hook} on={step >= 3} className="ss-doc hook">
        <b>
          <Webhook size={18} />
          ./check-push.sh
        </b>
        <span className={step >= 4 ? 'on new' : 'new'}>{t('hooks.demo.pretooluse')}</span>
      </Thing>
      <Thing at={[hook[0], hook[1] + 84]} on={step >= 5} className="ss-hook-tools">
        {['claude', 'codex'].map((tool) => (
          <AgentTile key={tool} target={tool} />
        ))}
      </Thing>
    </World>
  );
}
