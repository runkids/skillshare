import { http } from './http';
import type { UpdateResultItem } from './types/update';

/** A skill a CLI provides, with what its next update runs. */
export interface CLISkill {
  path: string;
  /** Empty for a CLI that is not on Skillshare's list. */
  provider?: string;
  label: string;
  /** Missing when it updates from GitHub. */
  command?: string;
  repo?: string;
  /** The command was approved on this computer. */
  approved?: boolean;
  /** The command Skillshare knows for the CLI, when the recorded one differs. */
  listedCommand?: string;
}

/** A listed CLI that is installed on this computer. */
export interface CLIProvider {
  id: string;
  label: string;
  bin: string;
  command?: string;
  repo?: string;
  skills: string[];
}

export interface CLISkills {
  /** Skills that need a source before an update reaches them. */
  setup: CLISkill[];
  recorded: CLISkill[];
  providers: CLIProvider[];
  /** A command can be typed only on the computer that runs the dashboard. */
  canEnterCommand: boolean;
}

interface CommandResult {
  results: UpdateResultItem[];
  notes?: string[];
}

export const cliSkillsApi = {
  listCliSkills: () => http.get<CLISkills>('/cli-skills'),
  /** Approves `command`, runs it once and replaces the skills; without one they come from GitHub. */
  updateCliSkills: (paths: string[], command?: string) =>
    http.post<CommandResult>('/cli-skills/update', { paths, command }),
  installFromCommand: (command: string, into?: string, force?: boolean) =>
    http.post<CommandResult>('/cli-skills/install', { command, into, force }),
};
