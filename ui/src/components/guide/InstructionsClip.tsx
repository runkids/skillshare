import { Check, FileText } from 'lucide-react';
import { Hand, Thing, World } from './Stage';
import { Lines, ToolFile } from './parts';
import { fan, shotAt } from './places';
import { useWords } from './useWords';

const TOOLS = [
  { target: 'claude', name: 'Claude', file: 'CLAUDE.md' },
  { target: 'codex', name: 'Codex', file: 'AGENTS.md' },
];

/*
 * One AGENTS.md is written once; every tool reads it through its own file, a later change too.
 * 1–2 two lines  3 hand to All  4 tick it  5 hand to Apply  6 press  7 the tools, lines
 * 8 they read both  9 back to the file  10 a new line  11 out again  12 every tool has it  13 end
 */
export default function InstructionsClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const { tools, lines } = fan(tall);
  const rules = [t('extras.demo.shared1'), t('extras.demo.shared2'), t('extras.demo.own2')];
  const near = { at: [0, 20], zoom: tall ? 1.05 : 1.6 } as const;
  const all = tall
    ? ({ at: [0, 150], zoom: 0.94 } as const)
    : ({ at: [310, 0], zoom: 0.98, lean: 8 } as const);
  return (
    <World
      shot={shotAt(step, [
        [0, near],
        [7, all],
        [9, near],
        [11, all],
      ])}
    >
      <Lines paths={lines} on={step >= 7} />
      <Thing at={[0, 0]} className="ss-doc">
        <b>
          <FileText size={18} />
          AGENTS.md
        </b>
        {rules.map((rule, i) => (
          <span
            key={rule}
            className={`${step >= [1, 2, 10][i] ? 'on' : ''} ${i === 2 ? 'new' : ''}`}
          >
            {rule}
          </span>
        ))}
      </Thing>
      <Thing
        at={[-62, 134]}
        on={step >= 3 && step < 9}
        className={`ss-go ${step === 4 ? 'down' : ''}`}
      >
        <span className={`ss-chk ${step >= 4 ? 'on' : ''}`}>
          {step >= 4 && <Check size={12} strokeWidth={3} />}
        </span>
        {t('instructions.who.all')}
      </Thing>
      <Thing
        at={[62, 134]}
        on={step >= 3 && step < 9}
        className={`ss-go ${step === 6 ? 'down' : ''}`}
      >
        {t('instructions.who.apply')}
      </Thing>
      {TOOLS.map((tool, i) => (
        <ToolFile
          key={tool.target}
          at={tools[i]}
          on={step >= 7}
          {...tool}
          wrote={
            step < 10
              ? [{ text: 'AGENTS.md', on: step >= 8, delay: i * 0.12 }]
              : [{ text: rules[2], on: step >= 12 }]
          }
        />
      ))}
      <Hand
        at={step < 3 ? [150, 210] : step < 5 ? [-52, 142] : [72, 142]}
        on={step >= 3 && step <= 6}
        down={step === 4 || step === 6}
      />
    </World>
  );
}
