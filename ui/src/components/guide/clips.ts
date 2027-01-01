import type { ComponentType } from 'react';
import {
  Anchor,
  Bot,
  Brain,
  FileText,
  FolderPlus,
  Folders,
  Gauge,
  GitBranch,
  GitMerge,
  PackageOpen,
  Plug,
  Puzzle,
  RefreshCw,
  Settings,
  ShieldCheck,
  Target,
  Users,
  type LucideIcon,
} from 'lucide-react';
import ExtrasClip from './ExtrasClip';
import HooksClip from './HooksClip';
import InstructionsClip from './InstructionsClip';
import McpClip from './McpClip';
import MemoryClip from './MemoryClip';
import * as projects from './films-projects';
import * as care from './films-care';
import * as connect from './films-connect';
import * as files from './films-files';
import * as skills from './films-skills';
import * as start from './films-start';
import * as targets from './films-targets';
import { cuesOf, type Story } from './story';

export interface Film {
  cues: readonly number[];
  /** The steps at which a line of its subtitles begins; line n is `guide.say.<id>.<n>` */
  says: readonly number[];
  /** A clip of its own, or one that is written as data */
  Clip?: ComponentType<{ step: number; tall: boolean }>;
  story?: Story;
}
/** Its name is `guide.clip.<id>`. */
export interface Clip {
  id: string;
  film: Film;
}
interface Chapter {
  /** Key of its name */
  name: string;
  icon: LucideIcon;
  clips: Clip[];
}

const film = (story: Story): Film => ({ cues: cuesOf(story), says: story.says, story });
const stories = (all: Record<string, Story>): Clip[] =>
  Object.entries(all).map(([id, story]) => ({ id, film: film(story) }));

/**
 * What skillshare is good for, on top of the list with a line each: `guide.why.<id>`. A film is in
 * one place only, here or in a chapter.
 */
export const HIGHLIGHTS: (Clip & { icon: LucideIcon })[] = [
  { icon: RefreshCw, id: 'how', film: film(start.how) },
  { icon: GitBranch, id: 'git', film: film(care.git) },
  { icon: Users, id: 'team', film: film(projects.team) },
  { icon: ShieldCheck, id: 'auditBlock', film: film(care.auditBlock) },
  { icon: GitMerge, id: 'update', film: film(skills.update) },
  {
    icon: Brain,
    id: 'memory',
    film: {
      cues: [600, 2200, 4000, 5200, 6300, 7600, 9500, 11000, 13500],
      says: [0, 2, 4, 6],
      Clip: MemoryClip,
    },
  },
];

/** How to do each thing, page by page. */
export const CHAPTERS: Chapter[] = [
  {
    name: 'layout.nav.skills',
    icon: Puzzle,
    clips: stories({
      install: skills.install,
      hub: skills.hub,
      newSkill: skills.newSkill,
      tracked: skills.tracked,
      cliSkill: skills.cliSkill,
      edit: skills.edit,
      skillTargets: skills.skillTargets,
      disable: skills.disable,
      uninstall: skills.uninstall,
    }),
  },
  {
    name: 'layout.nav.agents',
    icon: Bot,
    clips: stories({
      installAgent: skills.installAgent,
      agentConvert: skills.agentConvert,
    }),
  },
  {
    name: 'layout.nav.targets',
    icon: Target,
    clips: stories({
      addTarget: targets.addTarget,
      customTarget: targets.customTarget,
      account: targets.account,
      filter: targets.filter,
      collect: targets.collect,
      limit: targets.limit,
    }),
  },
  {
    name: 'layout.nav.sync',
    icon: RefreshCw,
    clips: stories({
      syncPreview: start.syncPreview,
      syncMode: targets.syncMode,
      naming: targets.naming,
    }),
  },
  {
    name: 'projects.title',
    icon: Folders,
    clips: stories({
      projectKinds: projects.projectKinds,
      addProject: projects.addProject,
      scanProjects: projects.scanProjects,
      projectPick: projects.projectPick,
      projectSwitch: projects.projectSwitch,
      projectMcp: projects.projectMcp,
      projectLocal: projects.projectLocal,
      gitExclude: projects.gitExclude,
      projectConfig: projects.projectConfig,
    }),
  },
  {
    name: 'layout.nav.extras',
    icon: FolderPlus,
    clips: [
      {
        id: 'extras',
        film: {
          cues: [600, 2300, 4000, 5400, 6200, 6600, 7700, 10600],
          says: [0, 3, 6],
          Clip: ExtrasClip,
        },
      },
      ...stories({
        extraFile: files.extraFile,
        extraPick: files.extraPick,
        extraConvert: files.extraConvert,
      }),
    ],
  },
  {
    name: 'guide.chapter.instructions',
    icon: FileText,
    clips: [
      {
        id: 'instructions',
        film: {
          cues: [500, 1500, 2800, 3500, 3900, 4600, 5100, 6200, 7900, 9100, 10200, 11300, 13800],
          says: [0, 3, 9],
          Clip: InstructionsClip,
        },
      },
      ...stories({
        instructionsOwn: files.instructionsOwn,
        instructionsConvert: files.instructionsConvert,
      }),
    ],
  },
  {
    name: 'guide.chapter.memory',
    icon: Brain,
    clips: stories({
      memoryConnect: files.memoryConnect,
      memoryCheck: files.memoryCheck,
      memoryPrompt: files.memoryPrompt,
      memoryGraph: files.memoryGraph,
      memoryTidy: files.memoryTidy,
      memoryArchive: files.memoryArchive,
      handoff: files.handoff,
    }),
  },
  {
    name: 'guide.chapter.mcp',
    icon: Plug,
    clips: [
      {
        id: 'mcp',
        film: {
          cues: [500, 1500, 2700, 3500, 3900, 4700, 5100, 6300, 7900, 10400],
          says: [0, 1, 5, 9],
          Clip: McpClip,
        },
      },
      ...stories({
        mcpImport: connect.mcpImport,
        mcpTools: connect.mcpTools,
        mcpCheck: connect.mcpCheck,
        mcpOff: connect.mcpOff,
        mcpServe: connect.mcpServe,
      }),
    ],
  },
  {
    name: 'guide.chapter.hooks',
    icon: Anchor,
    clips: [
      {
        id: 'hooks',
        film: { cues: [1200, 2500, 4000, 5400, 7600, 10500], says: [0, 2, 4, 5], Clip: HooksClip },
      },
      ...stories({
        hookFormats: connect.hookFormats,
        hookImport: connect.hookImport,
        hookBlock: connect.hookBlock,
        hookGit: connect.hookGit,
      }),
    ],
  },
  {
    name: 'guide.chapter.plugins',
    icon: PackageOpen,
    clips: stories({
      plugins: connect.plugins,
      pluginUnpack: connect.pluginUnpack,
      pluginImport: connect.pluginImport,
      pluginShare: connect.pluginShare,
    }),
  },
  {
    name: 'layout.nav.gitSync',
    icon: GitBranch,
    clips: stories({ gitConflict: care.gitConflict }),
  },
  {
    name: 'layout.nav.audit',
    icon: ShieldCheck,
    clips: stories({ audit: care.audit, auditAccept: care.auditAccept }),
  },
  {
    name: 'layout.nav.context',
    icon: Gauge,
    clips: stories({ context: care.context, contextMcp: care.contextMcp }),
  },
  {
    name: 'layout.nav.settings',
    icon: Settings,
    clips: stories({ backup: care.backup, doctor: care.doctor }),
  },
];
