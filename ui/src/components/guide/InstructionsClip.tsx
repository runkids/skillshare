import { FileText } from 'lucide-react';
import { Hand, Thing, World } from './Stage';
import { Lines, ToolFile } from './parts';
import { fan, shotAt } from './places';
import { useWords } from './useWords';

const TOOLS = [
  { target: 'claude', name: 'Claude', file: 'CLAUDE.md' },
  { target: 'codex', name: 'Codex', file: 'AGENTS.md' },
  { target: 'gemini', name: 'Gemini', file: 'GEMINI.md' },
];

/*
 * One AGENTS.md is written once; every tool reads it through its own file, a later change too.
 * 1–2 two lines  3 hand to Connect all  4 press  5 the tools, lines
 * 6 they read both  7 back to the file  8 a new line  9 out again  10 every tool has it  11 end
 */
export default function InstructionsClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const { tools, lines } = fan(tall);
  const rules = [t('extras.demo.shared1'), t('extras.demo.shared2'), t('extras.demo.own2')];
  const near = { at: [0, 20], zoom: tall ? 1.05 : 1.6 } as const;
  const all = tall
    ? ({ at: [0, 200], zoom: 0.84 } as const)
    : ({ at: [310, 0], zoom: 0.98, lean: 8 } as const);
  return (
    <World
      shot={shotAt(step, [
        [0, near],
        [5, all],
        [7, near],
        [9, all],
      ])}
    >
      <Lines paths={lines} on={step >= 5} />
      <Thing at={[0, 0]} className="ss-doc">
        <b>
          <FileText size={18} />
          AGENTS.md
        </b>
        {rules.map((rule, i) => (
          <span
            key={rule}
            className={`${step >= [1, 2, 8][i] ? 'on' : ''} ${i === 2 ? 'new' : ''}`}
          >
            {rule}
          </span>
        ))}
      </Thing>
      <Thing
        at={[0, 134]}
        on={step >= 3 && step < 7}
        className={`ss-go ${step === 4 ? 'down' : ''}`}
      >
        {t('instructions.shared.connectAll')}
      </Thing>
      {TOOLS.map((tool, i) => (
        <ToolFile
          key={tool.target}
          at={tools[i]}
          on={step >= 5}
          {...tool}
          wrote={
            step < 8
              ? [{ text: 'AGENTS.md', on: step >= 6, delay: i * 0.12 }]
              : [{ text: rules[2], on: step >= 10 }]
          }
        />
      ))}
      <Hand
        at={step < 3 ? [150, 210] : [28, 142]}
        on={step === 3 || step === 4}
        down={step === 4}
      />
    </World>
  );
}
