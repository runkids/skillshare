import { FileText } from 'lucide-react';
import { Thing, World } from './Stage';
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
 * 1–2 two lines  3 the tools, lines  4 they read both  5 back to the file  6 a new line
 * 7 out again  8 every tool has it  9 end
 */
export default function InstructionsClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const { tools, lines } = fan(tall);
  const rules = [t('extras.demo.shared1'), t('extras.demo.shared2'), t('extras.demo.own2')];
  const near = { at: [0, 0], zoom: tall ? 1.05 : 1.6 } as const;
  const all = tall
    ? ({ at: [0, 200], zoom: 0.84 } as const)
    : ({ at: [310, 0], zoom: 0.98, lean: 8 } as const);
  return (
    <World
      shot={shotAt(step, [
        [0, near],
        [3, all],
        [5, near],
        [7, all],
      ])}
    >
      <Lines paths={lines} on={step >= 3} />
      <Thing at={[0, 0]} className="ss-doc">
        <b>
          <FileText size={18} />
          AGENTS.md
        </b>
        {rules.map((rule, i) => (
          <span
            key={rule}
            className={`${step >= [1, 2, 6][i] ? 'on' : ''} ${i === 2 ? 'new' : ''}`}
          >
            {rule}
          </span>
        ))}
      </Thing>
      {TOOLS.map((tool, i) => (
        <ToolFile
          key={tool.target}
          at={tools[i]}
          on={step >= 3}
          {...tool}
          wrote={
            step < 6
              ? [{ text: 'AGENTS.md', on: step >= 4, delay: i * 0.12 }]
              : [{ text: rules[2], on: step >= 8 }]
          }
        />
      ))}
    </World>
  );
}
