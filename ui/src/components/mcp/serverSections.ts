import { plural } from '../../i18n';
import type { useT } from '../../i18n';
import { hasToolPolicy, piExposures, targetLabel, toolSummary } from './mcpView';
import { parseAgentOptions, type ServerDraft, type ServerValidation } from './mcpServerDraft';

/** One entry in the dialog's section list: what it is and what it holds right now. */
export interface SectionItem {
  id: string;
  label: string;
  summary: string;
  /** The section holds something that stops the save. */
  bad?: boolean;
  /** The section holds all it needs. */
  done?: boolean;
  /** The Agent whose own settings the section edits. */
  agent?: string;
}

export interface SectionGroup {
  label: string;
  items: SectionItem[];
}

export interface SectionInput {
  t: ReturnType<typeof useT>;
  draft: ServerDraft;
  validation: ServerValidation;
  off: boolean;
  serve: boolean;
  isProject: boolean;
  /** Whether the ticks follow the default targets; undefined when the dialog does not say. */
  follows?: boolean;
  /** Projects ticked to load the server, when the dialog offers them. */
  picked?: number;
  /** Display order of targets. */
  order: readonly string[];
  /** The Agent each account target writes to. */
  accountAgents: Readonly<Record<string, string>>;
  /** Agents whose own per-server fields can be set. */
  optionAgents: readonly string[];
  /** Agents the user asked to set fields for without ticking them. */
  extraAgents: readonly string[];
}

export const agentSection = (agent: string) => `agent-${agent}`;

/** The Agents that get their own section: ticked ones in target order, then any with fields typed or asked for. */
export function sectionAgents({
  draft,
  order,
  accountAgents,
  optionAgents,
  extraAgents,
}: Pick<SectionInput, 'draft' | 'order' | 'accountAgents' | 'optionAgents' | 'extraAgents'>) {
  // A target the order does not list yet still counts, after the listed ones.
  const ticked = [
    ...order.filter((x) => draft.targets.includes(x)),
    ...draft.targets.filter((x) => !order.includes(x)),
  ].map((x) => accountAgents[x] ?? x);
  const typed = Object.keys(draft.agentOptions).filter((a) => draft.agentOptions[a]?.trim());
  return [...new Set([...ticked, ...typed, ...extraAgents])].filter((a) =>
    optionAgents.includes(a),
  );
}

/** The dialog's sections in two groups: the server itself, and where and how it is written. */
export function serverSections(input: SectionInput): SectionGroup[] {
  const { t, draft, validation, off, serve, isProject, follows, picked } = input;
  const standard = t('mcp.nav.standard');
  const reach = (draft.http ? draft.url : draft.command).trim();
  const server: SectionItem[] = [
    {
      id: 'connection',
      label: t('mcp.nav.connection'),
      summary: (off ? validation.trimmed : reach) || t('mcp.nav.notFilled'),
      bad: Boolean(validation.nameError),
      done: Boolean(validation.trimmed) && !validation.nameError && (off || reach !== ''),
    },
  ];
  if (!off && !isProject)
    server.push({
      id: 'scope',
      label: t('mcp.shared.loadsIn'),
      summary: !draft.shared
        ? t('mcp.shared.everywhere')
        : picked === undefined
          ? t('mcp.shared.chosenShort')
          : t(plural('mcp.shared.badge', picked), { count: picked }),
    });
  if (!off && !serve)
    server.push({
      id: 'tools',
      label: t('mcp.tools.title'),
      summary: hasToolPolicy(draft.tools) ? toolSummary(t, draft.tools) : t('mcp.tools.all'),
      bad: Boolean(validation.toolsError),
    });

  const count = draft.targets.length;
  const mode = follows === true ? t('mcp.usesDefaults') : follows === false ? t('mcp.custom') : '';
  const agents: SectionItem[] = [
    {
      id: 'targets',
      label: t(off ? 'mcp.offTargets' : 'mcp.targets'),
      summary: [t(plural('mcp.nav.agentCount', count), { count }), mode]
        .filter(Boolean)
        .join(' · '),
      bad: off && count === 0,
    },
  ];
  // Pi has its own fields, so it takes its place among the Agents in target order.
  // Unticked, it stays listed while it holds settings, as other Agents do, so an error in them can be seen.
  const pi =
    !serve &&
    (draft.targets.includes('pi') ||
      Boolean(draft.piOptions.trim()) ||
      input.extraAgents.includes('pi'));
  const listed = off
    ? []
    : sectionAgents({
        ...input,
        optionAgents: [...input.optionAgents, ...(pi ? ['pi'] : [])],
        extraAgents: [...input.extraAgents, ...(pi ? ['pi'] : [])],
      });
  for (const agent of listed) {
    if (agent === 'pi') {
      const value = validation.options.value;
      const exposure = typeof value?.exposure === 'string' ? value.exposure : '';
      agents.push({
        id: 'pi',
        label: targetLabel('pi'),
        agent: 'pi',
        summary: validation.optionsError
          ? t('mcp.nav.needsFix')
          : [
              t(value?.enabled === false ? 'mcp.nav.piOff' : 'mcp.nav.piOn'),
              !exposure
                ? t('mcp.nav.piDefault')
                : piExposures.includes(exposure)
                  ? t(`mcp.piExposureShort.${exposure}`)
                  : exposure,
              // Anything else set, such as a description, shows too, so a Pi entry with settings never reads as untouched.
              ...(Object.keys(value ?? {}).some((key) => key !== 'enabled' && key !== 'exposure')
                ? [t('mcp.agentOptionsSet')]
                : []),
            ].join(' · '),
        bad: Boolean(validation.optionsError),
      });
      continue;
    }
    const text = draft.agentOptions[agent]?.trim() ?? '';
    const bad = Boolean(text) && !parseAgentOptions(text);
    agents.push({
      id: agentSection(agent),
      label: targetLabel(agent),
      agent,
      summary: bad ? t('mcp.nav.invalid') : text ? t('mcp.agentOptionsSet') : standard,
      bad,
    });
  }
  return [
    { label: t('mcp.nav.server'), items: server },
    { label: t('mcp.nav.agents'), items: agents },
  ];
}
