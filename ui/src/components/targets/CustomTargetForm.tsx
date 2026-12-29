import { useId } from 'react';
import type { ReactNode } from 'react';
import { Bot, FileText, Folder, Layers } from 'lucide-react';
import { useT } from '../../i18n';
import { Checkbox } from '../Input';
import { FieldHelp, JoinField, JoinPanel, JoinRow } from './JoinRow';
import { useHelpAt } from './useHelpAt';

/** Describe a tool skillshare does not know: a row is joined once its place is filled in. */
export default function CustomTargetForm({
  name,
  nameField,
  path,
  agentPath,
  instructions,
  instructionsExample,
  problem,
  skills,
  projectMode,
  onPath,
  onAgentPath,
  onInstructions,
  onSkills,
  disabled,
}: {
  name: string;
  nameField: ReactNode;
  path: string;
  agentPath: string;
  instructions: { path: string; import: boolean };
  instructionsExample: string;
  /** What is wrong with the instruction file's path */
  problem: string | null;
  skills: boolean;
  projectMode: boolean;
  onPath: (v: string) => void;
  onAgentPath: (v: string) => void;
  onInstructions: (v: { path: string; import: boolean }) => void;
  onSkills: (on: boolean) => void;
  disabled: boolean;
}) {
  const t = useT();
  const id = useId();
  const { at, watch } = useHelpAt();
  return (
    <div className="flex flex-col gap-4" {...watch}>
      <div data-help="name">{nameField}</div>
      <JoinPanel
        name={name.trim() || 'my-tool'}
        help={
          <FieldHelp
            at={at}
            problems={problem ? [{ id: `${id}file`, text: problem }] : []}
            lines={[
              { at: '', text: t('targets.add.createdHint') },
              { at: 'name', name: t('targets.add.name'), text: t('targets.add.nameHint') },
              {
                at: 'skills',
                id: `${id}skills`,
                name: 'Skills',
                text: t('targets.add.syncSkillsHint'),
              },
              {
                at: 'agents',
                id: `${id}agents`,
                name: 'Agents',
                text: t('targets.add.customAgentsHint'),
              },
              {
                at: 'file',
                id: `${id}file`,
                name: 'AGENTS.md',
                text: t(
                  projectMode
                    ? 'targets.add.instructionsHintProject'
                    : 'targets.add.instructionsHint',
                ),
              },
            ]}
          />
        }
      >
        <JoinRow
          icon={Layers}
          label="Skills"
          on={skills && path.trim() !== ''}
          help="skills"
          control={
            <Checkbox
              label={t('targets.add.syncSkills')}
              hideLabel
              checked={skills}
              onChange={onSkills}
              disabled={disabled}
            />
          }
        >
          <JoinField
            id="target-path"
            help={`${id}skills`}
            label={t('targets.add.skillsFolder')}
            icon={Folder}
            value={path}
            onChange={onPath}
            placeholder="~/tools/my-tool/skills"
            disabled={disabled}
          />
        </JoinRow>
        <JoinRow icon={Bot} label="Agents" on={agentPath.trim() !== ''} help="agents">
          <JoinField
            id="target-agent-path"
            help={`${id}agents`}
            label={t('targets.add.agentsFolder')}
            icon={Folder}
            value={agentPath}
            onChange={onAgentPath}
            placeholder={t('targets.add.optional')}
            disabled={disabled}
          />
        </JoinRow>
        <JoinRow
          icon={FileText}
          label="AGENTS.md"
          on={instructions.path.trim() !== '' && !problem}
          help="file"
        >
          <JoinField
            id="target-instructions"
            help={`${id}file`}
            label={t('targets.add.instructionsFile')}
            icon={FileText}
            value={instructions.path}
            onChange={(next) => onInstructions({ ...instructions, path: next })}
            placeholder={instructionsExample}
            bad={Boolean(problem)}
            disabled={disabled}
          />
        </JoinRow>
      </JoinPanel>
      {instructions.path.trim() && (
        <Checkbox
          label={t('instructions.setup.import')}
          checked={instructions.import}
          onChange={(v) => onInstructions({ ...instructions, import: v })}
          size="sm"
          disabled={disabled}
        />
      )}
    </div>
  );
}
