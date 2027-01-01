import type { ProjectList } from '../../api/client';
import { useT } from '../../i18n';
import AgentSelect from '../AgentSelect';
import { targetLabel } from '../mcp/mcpView';

interface Props {
  tools: ProjectList['tools'];
  /** Tools listed before the rest: the ones found on this machine */
  common: string[];
  selected: string[];
  onChange: (next: string[]) => void;
  disabled?: boolean;
  /** Shown in the trigger in place of the tool names. */
  summary?: string;
  className?: string;
}

/** The tools used in one project, from every tool that has a project path. */
export default function ProjectTools({
  tools,
  common,
  selected,
  onChange,
  disabled,
  summary,
  className,
}: Props) {
  const t = useT();
  const names = tools.map((x) => x.name);
  // The tools on this machine come first; the search box finds the rest.
  const ordered = [
    ...names.filter((x) => common.includes(x)),
    ...names.filter((x) => !common.includes(x)),
  ];
  return (
    <AgentSelect
      ariaLabel={t('projects.targets')}
      values={selected}
      onChangeValues={(next) => onChange(names.filter((x) => next.includes(x)))}
      placeholder={t('projects.tools.choose')}
      agents={ordered.map((name) => ({ value: name, label: targetLabel(name) }))}
      disabled={disabled}
      summary={summary}
      className={className}
    />
  );
}
