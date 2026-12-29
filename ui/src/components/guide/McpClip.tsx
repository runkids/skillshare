import { Plug, RefreshCw } from 'lucide-react';
import { Flyer, Hand, Thing, World } from './Stage';
import { ToolFile } from './parts';
import { fan, shotAt } from './places';
import { useWords } from './useWords';

const TOOLS = [
  { target: 'claude', name: 'Claude', file: '.claude.json', wrote: '"github": { … }' },
  { target: 'codex', name: 'Codex', file: 'config.toml', wrote: '[mcp_servers.github]' },
  { target: 'cursor', name: 'Cursor', file: 'mcp.json', wrote: '"github": { … }' },
];

/*
 * One MCP is filled in once, and a sync writes it into every tool's own config file.
 * 1 its name  2 its command  3 hand to Sync  4 press  5 the tools, lines  6 written  7 closer  8 end
 */
export default function McpClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const { tools, lines } = fan(tall, 76);
  return (
    <World
      shot={shotAt(step, [
        [0, { at: [0, 30], zoom: tall ? 1.05 : 1.6 }],
        [5, { at: tall ? [0, 190] : [310, 20], zoom: tall ? 0.94 : 1, lean: tall ? 0 : 8 }],
        [7, { at: tall ? [24, 340] : [600, 0], zoom: tall ? 1.05 : 1.4 }],
      ])}
    >
      <Thing at={[0, 0]} className="ss-doc short">
        <b>
          <Plug size={18} />
          MCP
        </b>
        <span className={`font-mono ${step >= 1 ? 'on' : ''}`}>github</span>
        <span className={`font-mono ${step >= 2 ? 'on' : ''}`}>npx -y …/server-github</span>
      </Thing>
      <Thing at={[0, 112]} on={step >= 3} className={`ss-go ${step === 4 ? 'down' : ''}`}>
        <RefreshCw size={16} />
        {t('layout.nav.sync')}
      </Thing>
      {TOOLS.map(({ wrote, ...tool }, i) => (
        <ToolFile
          key={tool.target}
          at={tools[i]}
          on={step >= 5}
          code
          {...tool}
          wrote={[{ text: wrote, on: step >= 6, delay: i * 0.12 }]}
        />
      ))}
      {lines.map((path, i) => (
        <Flyer key={path} path={path} go={step === 5} delay={0.15 + i * 0.12}>
          <Plug size={16} />
          github
        </Flyer>
      ))}
      <Hand
        at={step < 3 ? [150, 190] : [28, 120]}
        on={step === 3 || step === 4}
        down={step === 4}
      />
    </World>
  );
}
