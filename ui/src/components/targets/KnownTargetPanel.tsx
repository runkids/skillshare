import { useState } from 'react';
import type { ReactNode } from 'react';
import { Bot, FileText, Folder, Layers, Pencil, Plug } from 'lucide-react';
import type { AvailableTarget } from '../../api/client';
import { mcpTargets } from '../../api/mcp';
import { shortenHome } from '../../lib/paths';
import { useT } from '../../i18n';
import { mcpClient } from '../mcp/mcpView';
import { SwitchMark } from '../Switch';
import { JoinPanel, JoinRow } from './JoinRow';

/** A folder as text, with a pencil that turns it into a field in the same place. */
function EditablePath({
  id,
  name,
  label,
  value,
  hint,
  onChange,
  disabled,
}: {
  id: string;
  name: string;
  label: string;
  value: string;
  hint: string;
  onChange: (v: string) => void;
  disabled: boolean;
}) {
  const t = useT();
  const [editing, setEditing] = useState(false);
  if (editing)
    return (
      <span className="ss-fld">
        <span className="ss-inp">
          <Folder size={15} className="shrink-0 text-ink-3" />
          <input
            id={id}
            className="font-mono"
            autoFocus
            value={value}
            onChange={(e) => onChange(e.target.value)}
            aria-label={label}
            aria-describedby={`${id}-hint`}
            spellCheck={false}
            autoComplete="off"
            disabled={disabled}
          />
        </span>
        <span id={`${id}-hint`} className="hp">
          {hint}
        </span>
      </span>
    );
  return (
    <span className="flex min-w-0 items-center gap-1 pl-2.5">
      <span dir="ltr" className="truncate font-mono text-[13px] rtl:text-right" title={value}>
        {shortenHome(value)}
      </span>
      <button
        type="button"
        className="ss-ib ml-auto !h-7 !w-7 shrink-0"
        aria-label={t('targets.add.changeFolder', { name })}
        onClick={() => setEditing(true)}
        disabled={disabled}
      >
        <Pencil size={13} />
      </button>
    </span>
  );
}

/** Under the picked tool: everything skillshare keeps, joined to where that tool reads it. */
export default function KnownTargetPanel({
  tool,
  path,
  agentPath,
  onPath,
  onAgentPath,
  skills,
  onSkills,
  skillsOff,
  mcpPath,
  disabled,
}: {
  tool: AvailableTarget;
  path: string;
  agentPath: string;
  onPath: (v: string) => void;
  onAgentPath: (v: string) => void;
  skills: boolean;
  onSkills: (on: boolean) => void;
  /** Said in place of the folder while skills are not synced */
  skillsOff: string;
  mcpPath?: string;
  disabled: boolean;
}) {
  const t = useT();
  const rows: ReactNode[] = [];
  // The lines are drawn one after another, down the panel.
  const delay = () => rows.length * 0.07;
  rows.push(
    <JoinRow
      key="skills"
      icon={Layers}
      label="Skills"
      on={skills}
      control={
        <button
          type="button"
          role="switch"
          aria-checked={skills}
          aria-label={t('targets.add.syncSkills')}
          onClick={() => onSkills(!skills)}
          disabled={disabled}
        >
          <SwitchMark checked={skills} />
        </button>
      }
    >
      {skills ? (
        <EditablePath
          id="target-path"
          name="Skills"
          label={t('targets.add.skillsFolder')}
          value={path}
          onChange={onPath}
          hint={
            tool.detected
              ? t('targets.add.detectedHint', { name: tool.name })
              : t('targets.add.createdHint')
          }
          disabled={disabled}
        />
      ) : (
        <span className="off">{skillsOff}</span>
      )}
    </JoinRow>,
  );
  if (tool.agentPath)
    rows.push(
      <JoinRow key="agents" icon={Bot} label="Agents" on delay={delay()}>
        <EditablePath
          id="target-agent-path"
          name="Agents"
          label={t('targets.add.agentsFolder')}
          value={agentPath}
          onChange={onAgentPath}
          hint={t('targets.add.agentsHint')}
          disabled={disabled}
        />
      </JoinRow>,
    );
  if ((mcpTargets as readonly string[]).includes(mcpClient(tool.name)))
    rows.push(
      <JoinRow key="mcp" icon={Plug} label="MCP" on delay={delay()}>
        <span className="path" title={mcpPath}>
          {mcpPath ? <bdi dir="ltr">{shortenHome(mcpPath)}</bdi> : t('targets.add.mcpConfig')}
        </span>
      </JoinRow>,
    );
  if (tool.instructionsFile)
    rows.push(
      <JoinRow key="instructions" icon={FileText} label="AGENTS.md" on delay={delay()}>
        <span className="path" title={tool.instructionsPath ?? tool.instructionsFile}>
          <bdi dir="ltr">{shortenHome(tool.instructionsPath ?? tool.instructionsFile)}</bdi>
        </span>
      </JoinRow>,
    );
  return <JoinPanel name={tool.name}>{rows}</JoinPanel>;
}
