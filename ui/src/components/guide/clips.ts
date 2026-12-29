import type { ComponentType } from 'react';
import {
  Anchor,
  Bot,
  Brain,
  FileText,
  FolderGit2,
  FolderPlus,
  Folders,
  Gauge,
  GitBranch,
  PackageOpen,
  Plug,
  Puzzle,
  Settings,
  ShieldCheck,
  Sparkles,
  Target,
  type LucideIcon,
} from 'lucide-react';
import ExtrasClip from './ExtrasClip';
import HooksClip from './HooksClip';
import InstructionsClip from './InstructionsClip';
import McpClip from './McpClip';
import MemoryClip from './MemoryClip';
import InstallClip from './InstallClip';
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

const stories = (all: Record<string, Story>): Clip[] =>
  Object.entries(all).map(([id, story]) => ({
    id,
    film: { cues: cuesOf(story), says: story.says, story },
  }));

export const CHAPTERS: Chapter[] = [
  {
    name: 'guide.chapter.start',
    icon: Sparkles,
    clips: stories({
      how: start.how,
      syncPreview: start.syncPreview,
      mode: start.mode,
      projectKinds: projects.projectKinds,
    }),
  },
  {
    name: 'layout.nav.skills',
    icon: Puzzle,
    clips: [
      {
        id: 'install',
        film: {
          cues: [700, 1900, 2700, 3000, 4500, 4800, 6800, 7200, 8200, 8500, 9500, 12300],
          says: [0, 4, 8],
          Clip: InstallClip,
        },
      },
      ...stories({
        options: skills.options,
        tracked: skills.tracked,
        update: skills.update,
        hub: skills.hub,
        newSkill: skills.newSkill,
        edit: skills.edit,
        skillTargets: skills.skillTargets,
        disable: skills.disable,
        uninstall: skills.uninstall,
      }),
    ],
  },
  {
    name: 'layout.nav.agents',
    icon: Bot,
    clips: stories({
      installAgent: skills.installAgent,
      agentSupport: skills.agentSupport,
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
      syncMode: targets.syncMode,
      filter: targets.filter,
      naming: targets.naming,
      collect: targets.collect,
      limit: targets.limit,
    }),
  },
  {
    name: 'guide.chapter.projects',
    icon: Folders,
    clips: stories({
      addProject: projects.addProject,
      scanProjects: projects.scanProjects,
      projectPick: projects.projectPick,
      projectMcp: projects.projectMcp,
      projectLocal: projects.projectLocal,
      gitExclude: projects.gitExclude,
    }),
  },
  {
    name: 'guide.chapter.projectMode',
    icon: FolderGit2,
    clips: stories({
      projectMode: projects.projectMode,
      projectConfig: projects.projectConfig,
      teammate: projects.teammate,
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
          cues: [500, 1500, 2800, 3700, 4200, 5300, 7000, 8200, 9300, 10400, 12900],
          says: [0, 3, 7],
          Clip: InstructionsClip,
        },
      },
      ...stories({
        instructionsRead: files.instructionsRead,
        instructionsOwn: files.instructionsOwn,
        instructionsConvert: files.instructionsConvert,
      }),
    ],
  },
  {
    name: 'guide.chapter.memory',
    icon: Brain,
    clips: [
      {
        id: 'memory',
        film: {
          cues: [600, 2200, 4000, 5200, 6300, 7600, 9500, 11000, 13500],
          says: [0, 2, 4, 6],
          Clip: MemoryClip,
        },
      },
      ...stories({
        memoryConnect: files.memoryConnect,
        memoryCheck: files.memoryCheck,
        memoryPrompt: files.memoryPrompt,
        memoryTidy: files.memoryTidy,
        handoff: files.handoff,
      }),
    ],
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
        film: { cues: [1200, 2500, 4000, 5400, 7600, 10000], says: [0, 2, 4], Clip: HooksClip },
      },
      ...stories({
        hookFormats: connect.hookFormats,
        hookImport: connect.hookImport,
        hookGit: connect.hookGit,
      }),
    ],
  },
  {
    name: 'guide.chapter.plugins',
    icon: PackageOpen,
    clips: stories({
      plugins: connect.plugins,
      pluginAdd: connect.pluginAdd,
      pluginUnpack: connect.pluginUnpack,
      pluginImport: connect.pluginImport,
      pluginShare: connect.pluginShare,
    }),
  },
  {
    name: 'layout.nav.gitSync',
    icon: GitBranch,
    clips: stories({ git: care.git, gitConflict: care.gitConflict }),
  },
  {
    name: 'layout.nav.audit',
    icon: ShieldCheck,
    clips: stories({
      audit: care.audit,
      auditBlock: care.auditBlock,
      auditAccept: care.auditAccept,
    }),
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
