import type { ComponentProps } from 'react';
import { useT } from '../i18n';
import AgentIcon from './AgentIcon';
import { Select, type SelectOption } from './Select';

interface Props extends Omit<ComponentProps<typeof Select>, 'options' | 'search'> {
  /** What to list: the value is the tool's name, which also picks its logo unless it has one. */
  agents: SelectOption[];
}

/** Picks one tool or several from a list with logos and a search box. */
export default function AgentSelect({ agents, ...rest }: Props) {
  const t = useT();
  return (
    <Select
      {...rest}
      options={agents.map((a) => ({
        ...a,
        // An entry for every tool at once has no logo of its own.
        icon: a.icon ?? (a.value && <AgentIcon target={a.value} size={rest.values ? 13 : 16} />),
      }))}
      search={{
        placeholder: t('projects.tools.search'),
        empty: t('projects.tools.noMatch'),
        clear: t('resources.search.clear'),
      }}
    />
  );
}
