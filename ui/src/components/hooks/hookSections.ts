import { plural } from '../../i18n';
import type { useT } from '../../i18n';
import type { SectionGroup } from '../SectionNav';
import { draftEmpty, draftRows } from './hookCatalog';
import { bindingInvalid, isCodeAgent } from './hooksView';
import type { BindingCheck, BindingDraft } from './hooksView';

export interface HookSectionInput {
  t: ReturnType<typeof useT>;
  /** The trimmed name. */
  name: string;
  nameError: string;
  /** Ticked target keys in display order. */
  order: readonly string[];
  agentOf: (key: string) => string;
  labelOf: (key: string) => string;
  draftOf: (key: string) => BindingDraft;
  checks: Readonly<Record<string, BindingCheck>>;
}

export const targetSection = (key: string) => `target-${key}`;

/** The hook dialog's sections: the hook itself, then its targets and one section per ticked target. */
export function hookSections(input: HookSectionInput): SectionGroup[] {
  const { t, name, nameError, order, agentOf, labelOf, draftOf, checks } = input;
  const targets = order.map((key) => {
    const agent = agentOf(key);
    const draft = draftOf(key);
    const base = { id: targetSection(key), label: labelOf(key), agent };
    // An unfilled target stops the save as a blank name does: it reads as not filled, not as an error.
    if (draftEmpty(agent, draft)) return { ...base, summary: t('hooks.tabUnfilled') };
    if (bindingInvalid(checks[key])) return { ...base, summary: t('hooks.tabInvalid'), bad: true };
    // Git and code targets hold no command rows to count.
    const rows = agent === 'git' || isCodeAgent(agent) ? null : draftRows(draft);
    const count = rows?.length ?? 0;
    return {
      ...base,
      summary: rows ? t(plural('hooks.commandCount', count), { count }) : t('common.filledIn'),
      done: true,
    };
  });
  return [
    {
      label: t('hooks.nav.hook'),
      items: [
        {
          id: 'basics',
          label: t('hooks.nav.basics'),
          summary: name || t('hooks.tabUnfilled'),
          bad: Boolean(nameError),
          done: Boolean(name) && !nameError,
        },
      ],
    },
    {
      label: t('mcp.nav.agents'),
      items: [
        {
          id: 'targets',
          label: t('hooks.agents'),
          summary: t(plural('mcp.nav.agentCount', order.length), { count: order.length }),
        },
        ...targets,
      ],
    },
  ];
}
