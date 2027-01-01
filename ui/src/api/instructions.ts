import { http } from './http';
import type {
  ConvertMethod,
  InstructionsChange,
  InstructionsMode,
  InstructionsPreview,
  InstructionsPreviewChange,
  InstructionsWarning,
  ProjectInstructions,
  ProjectInstructionsReach,
  SharedCopyResult,
  SharedInstructionsFile,
  SharedInstructionsTarget,
  SharedRestorePreview,
  TargetFile,
  TargetFileList,
  TargetInstructions,
  TargetInstructionsSetup,
} from './types/instructions';

type ModeOn = { target: string } | { path: string };
const pathOf = (on: ModeOn) => ('path' in on ? { path: on.path } : {});
const modePath = (name: string, on: ModeOn) =>
  `/instructions/${encodeURIComponent(name)}/${'path' in on ? 'locations' : `targets/${encodeURIComponent(on.target)}`}/mode`;

export const instructionsApi = {
  getTargetInstructions: (name: string) =>
    http.get<TargetInstructions>(`/targets/${encodeURIComponent(name)}/instructions`),
  putTargetInstructions: (name: string, content: string, expectedVersion?: string) =>
    http.put<{ success: boolean }>(`/targets/${encodeURIComponent(name)}/instructions`, {
      content,
      expectedVersion,
    }),
  convertTargetInstructions: (
    name: string,
    body: {
      method: ConvertMethod;
      keep_tool_lines: boolean;
      share_as?: string;
      share_into?: string;
      apply: boolean;
    },
  ) =>
    http.post<{ changes: InstructionsChange[] }>(
      `/targets/${encodeURIComponent(name)}/instructions/convert`,
      body,
    ),
  setTargetInstructionsSetup: (name: string, setup: TargetInstructionsSetup) =>
    http.put<{ success: boolean }>(
      `/targets/${encodeURIComponent(name)}/instructions/setup`,
      setup,
    ),
  removeTargetInstructionsSetup: (name: string) =>
    http.delete<{ success: boolean }>(`/targets/${encodeURIComponent(name)}/instructions/setup`),
  // A target's other files
  listTargetFiles: (name: string) =>
    http.get<TargetFileList>(`/targets/${encodeURIComponent(name)}/files`),
  getTargetFile: (name: string, path: string) =>
    http.get<TargetFile & { content: string; contentVersion?: string }>(
      `/targets/${encodeURIComponent(name)}/files/content?path=${encodeURIComponent(path)}`,
    ),
  putTargetFile: (name: string, path: string, content: string, expectedVersion?: string) =>
    http.put<TargetFile & { content: string; contentVersion?: string }>(
      `/targets/${encodeURIComponent(name)}/files/content?path=${encodeURIComponent(path)}`,
      { content, expectedVersion },
    ),
  addTargetFile: (name: string, path: string) =>
    http.post<TargetFileList>(`/targets/${encodeURIComponent(name)}/files`, { path }),
  removeTargetFile: (name: string, path: string) =>
    http.delete<TargetFileList>(
      `/targets/${encodeURIComponent(name)}/files?path=${encodeURIComponent(path)}`,
    ),
  listSharedInstructions: () =>
    http.get<{
      files: SharedInstructionsFile[];
      targets: SharedInstructionsTarget[];
      file_links: boolean;
    }>('/instructions'),
  createSharedInstructions: (body: { name: string; content?: string; from_target?: string }) =>
    http.post<{ success: boolean; path: string }>('/instructions', body),
  getSharedInstructionsContent: (name: string) =>
    http.get<{
      name: string;
      path: string;
      exists: boolean;
      content: string;
      contentVersion?: string;
    }>(`/instructions/${encodeURIComponent(name)}/content`),
  /** Saves the shared file; its copy targets are rewritten too (copies). */
  putSharedInstructionsContent: (name: string, content: string, expectedVersion?: string) =>
    http.put<{ success: boolean; contentVersion: string; copies?: SharedCopyResult[] }>(
      `/instructions/${encodeURIComponent(name)}/content`,
      { content, expectedVersion },
    ),
  /** Sets exactly which shared files each target uses; [] restores their own files. `mode` is for the ones not attached yet. */
  assignSharedInstructions: (targets: string[], extras: string[], mode?: InstructionsMode) =>
    http.post<{ success: boolean; errors: string[]; warnings?: InstructionsWarning[] }>(
      '/instructions/assign',
      { targets, extras, mode },
    ),
  /** What attaching the shared files would write. `mode` is for the ones not attached yet. */
  previewSharedAssign: (targets: string[], extras: string[], mode?: InstructionsMode) =>
    http.post<InstructionsPreview>('/instructions/assign', {
      targets,
      extras,
      mode,
      dry_run: true,
    }),
  /** Writes what previewSharedAssign showed, or fails when a file changed since. */
  applySharedAssign: (
    targets: string[],
    extras: string[],
    mode: InstructionsMode | undefined,
    token: string,
  ) =>
    http.post<{ success: boolean; errors: string[]; warnings?: InstructionsWarning[] }>(
      '/instructions/assign',
      { targets, extras, mode, token },
    ),
  /** What a sync would write. A place other than a target is named by its `path`; none means all. */
  previewSharedSync: (name: string, targets: string[] = []) => {
    const params = new URLSearchParams(targets.map((target) => ['target', target]));
    return http.get<InstructionsPreview>(
      `/instructions/${encodeURIComponent(name)}/sync-preview${targets.length ? `?${params}` : ''}`,
    );
  },
  applySharedSync: (name: string, targets: string[], token: string) =>
    http.post<{ success: boolean; changes: InstructionsPreviewChange[] }>(
      `/instructions/${encodeURIComponent(name)}/sync`,
      { ...(targets.length && { targets }), token },
    ),
  restoreSharedInstructions: (name: string, target: string) =>
    http.post<{ success: boolean; errors: string[] }>(
      `/instructions/${encodeURIComponent(name)}/restore`,
      { target },
    ),
  /** What another mode would write to a target's file, or to a location's when `on` has its `path`. */
  previewSharedInstructionsMode: (name: string, on: ModeOn, mode: InstructionsMode) =>
    http.put<InstructionsPreview>(modePath(name, on), { ...pathOf(on), mode, dry_run: true }),
  /** Writes what previewSharedInstructionsMode showed, or fails when a file changed since. */
  setSharedInstructionsMode: (name: string, on: ModeOn, mode: InstructionsMode, token: string) =>
    http.put<{ success: boolean; warnings?: InstructionsWarning[] }>(modePath(name, on), {
      ...pathOf(on),
      mode,
      token,
    }),
  getSharedRestorePreview: (name: string, target: string) =>
    http.get<SharedRestorePreview>(
      `/instructions/${encodeURIComponent(name)}/restore-preview?target=${encodeURIComponent(target)}`,
    ),
  addInstructionLocation: (name: string, body: { path: string; as?: string; mode?: string }) =>
    http.post<{ success: boolean; warnings?: InstructionsWarning[] }>(
      `/instructions/${encodeURIComponent(name)}/locations`,
      body,
    ),
  removeInstructionLocation: (name: string, path: string) =>
    http.delete<{ success: boolean; warnings?: InstructionsWarning[] }>(
      `/instructions/${encodeURIComponent(name)}/locations?path=${encodeURIComponent(path)}`,
    ),
  getLocationRestorePreview: (name: string, path: string) =>
    http.get<SharedRestorePreview>(
      `/instructions/${encodeURIComponent(name)}/locations/restore-preview?path=${encodeURIComponent(path)}`,
    ),
  /** Settles a modified target, or a location when `on` has its `path`. */
  resolveSharedInstructions: (
    name: string,
    on: { target: string } | { path: string },
    action: 'collect' | 'reapply',
  ) =>
    http.post<{ success: boolean }>(`/instructions/${encodeURIComponent(name)}/resolve`, {
      ...on,
      action,
    }),
  getProjectInstructions: () => http.get<ProjectInstructions>('/instructions/project'),
  putProjectInstructions: (content: string, expectedVersion?: string) =>
    http.put<{ success: boolean; contentVersion: string }>('/instructions/project', {
      content,
      expectedVersion,
    }),
  addProjectInstructionsShim: (target: string) =>
    http.post<{ success: boolean; target: ProjectInstructionsReach }>(
      '/instructions/project/shim',
      { target },
    ),
};
