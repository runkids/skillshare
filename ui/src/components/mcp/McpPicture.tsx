import { Plug } from 'lucide-react';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { PlaceCard, Wires } from '../explain/Fan';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

const WAITS = [0];
const FILES = [
  {
    target: 'claude',
    name: 'Claude',
    file: '.claude.json',
    project: '.mcp.json',
    wrote: '"github": { … }',
  },
  { target: 'codex', name: 'Codex', file: 'config.toml', wrote: '[mcp_servers.github]' },
  { target: 'cursor', name: 'Cursor', file: 'mcp.json', wrote: '"github": { … }' },
];

/** One MCP, filled in once, goes into every tool's own config file. */
export default function McpPicture() {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const { box, step, replay } = useSteps(WAITS);
  const on = step >= 1;
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-fan">
        <div className="ss-ex-card flex flex-col gap-1 p-3">
          <span className="flex items-center gap-[7px] font-mono text-[13px] font-semibold text-ink">
            <Plug size={15} className="text-ink-2" />
            github
          </span>
          <span className="truncate font-mono text-[12px] text-ink-3">npx -y …/server-github</span>
        </div>
        <Wires
          on={on}
          width={104}
          runs={FILES.map((_, i) => ({ from: 85, to: 25 + i * 60, delay: i * 0.22 }))}
        />
        <div className="files">
          {FILES.map(({ target, name, file, project, wrote }, i) => (
            <PlaceCard
              key={target}
              on={on}
              icon={<AgentTile target={target} />}
              name={name}
              file={(isProjectMode && project) || file}
              before={t('mcp.demo.before')}
              wrote={[{ text: wrote, delay: i * 0.22 }]}
            />
          ))}
        </div>
      </div>
    </PagePicture>
  );
}
