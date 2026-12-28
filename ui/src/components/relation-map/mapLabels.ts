import { Bot, FolderPlus, Package, Plug, Puzzle, Webhook, type LucideIcon } from 'lucide-react';
import { projectUrl } from '../projects/projectView';
import type { Dest, Kind } from './mapModel';

/** The kinds as the sidebar names them; these stay in English. */
export const KIND_LABEL: Record<Kind, string> = {
  skill: 'Skills',
  agent: 'Agents',
  extra: 'Extras',
  mcp: 'MCP',
  hooks: 'Hooks',
  plugin: 'Plugins',
};
export const KIND_ICON: Record<Kind, LucideIcon> = {
  skill: Puzzle,
  agent: Bot,
  extra: FolderPlus,
  mcp: Plug,
  hooks: Webhook,
  plugin: Package,
};
/** Hooks have no colour of their own; their tile uses the extras one. */
export const kindColor = (kind: Kind) => `var(--c-${kind === 'hooks' ? 'extra' : kind})`;

const PAGE = { extra: '/extras', mcp: '/mcp', hooks: '/hooks', plugin: '/plugins' } as const;
const PROJECT_TAB = { agent: 'agents', extra: 'extras', mcp: 'mcp', hooks: 'hooks' } as const;

/** Where one kind is changed for one destination, and what that page is called (an i18n key, or a kind's own name). */
export function doorOf(kind: Kind, dest: Dest): { to: string; page: string; translate: boolean } {
  if (dest.type === 'project')
    return {
      to: projectUrl(
        dest.targets[0]?.project ?? dest.id.slice('project:'.length),
        kind === 'skill' || kind === 'plugin' ? undefined : PROJECT_TAB[kind],
      ),
      page: 'projects.title',
      translate: true,
    };
  if (kind === 'skill' || kind === 'agent')
    return {
      to: `/targets/${encodeURIComponent(dest.id)}${kind === 'agent' ? '?tab=agents' : ''}`,
      page: 'layout.nav.targets',
      translate: true,
    };
  return { to: PAGE[kind], page: KIND_LABEL[kind], translate: false };
}
