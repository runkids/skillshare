import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { Folders, Plug, RefreshCw, Webhook } from 'lucide-react';
import { hooksApi, type HookInventory } from '../api/hooks';
import { api, ApiError, type ProjectList, type ProjectResource } from '../api/client';
import { mcpApi, mcpTargets, projectMCPClients } from '../api/mcp';
import Button from '../components/Button';
import EmptyState from '../components/EmptyState';
import PageHeader from '../components/PageHeader';
import { PageSkeleton } from '../components/Skeleton';
import SegmentedControl from '../components/SegmentedControl';
import { useToast } from '../components/Toast';
import HooksScope from '../components/hooks/HooksScope';
import MCPProjectView from '../components/mcp/MCPProjectView';
import ProjectSyncDialog from '../components/projects/ProjectSyncDialog';
import RemoveProjectDialog from '../components/projects/RemoveProjectDialog';
import ProjectExtrasTab from '../components/projects/ProjectExtrasTab';
import ProjectResourceTab from '../components/projects/ProjectResourceTab';
import { removeProject } from '../components/projects/projectActions';
import TargetOmpExtensions from '../components/targets/TargetOmpExtensions';
import TargetPiExtensions from '../components/targets/TargetPiExtensions';
import { projectHealth, projectRows, type ProjectRow } from '../components/projects/projectView';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { shortenHome } from '../lib/paths';
import { useT, plural } from '../i18n';
import {
  useAvailableTargetsQuery,
  useExtrasDiffQuery,
  useHooksQuery,
  useMcpQuery,
} from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import Tabs, { TabLink } from '../components/Tabs';

type MCPList = Awaited<ReturnType<typeof mcpApi.list>>;
type Tab = 'skills' | 'agents' | 'extras' | 'mcp' | 'hooks' | 'extensions';
const TABS: Tab[] = ['skills', 'agents', 'extras', 'mcp', 'hooks', 'extensions'];
const LABEL = {
  skills: 'Skills',
  agents: 'Agents',
  extras: 'Extras',
  mcp: 'MCP',
  hooks: 'Hooks',
  extensions: 'Extensions',
};
/** Tabs that are not the skills or agents form: they have their own content and no Save. */
const OTHER_TABS: Tab[] = ['extras', 'mcp', 'hooks', 'extensions'];
const EVERYTHING: ProjectResource = { mode: 'merge', include: [], exclude: [] };

export default function ProjectDetailPage() {
  const { root = '' } = useParams();
  const t = useT();
  const list = useQuery({
    queryKey: queryKeys.projects,
    queryFn: () => api.listProjects(),
    staleTime: staleTimes.targets,
  });
  const mcp = useMcpQuery();
  const hooks = useHooksQuery();
  const project = projectRows(list.data, mcp.data, hooks.data).find((p) => p.path === root);

  if (list.isPending || mcp.isPending || hooks.isPending) return <PageSkeleton />;
  if (list.error)
    return (
      <div className="ss-note bad">
        <span className="flex-1">{list.error.message}</span>
      </div>
    );
  if (!project || !list.data) {
    return (
      <EmptyState
        icon={Folders}
        title={t('projects.notFound', { name: shortenHome(root) })}
        action={
          <Link to="/projects">
            <Button variant="secondary">{t('projects.back')}</Button>
          </Link>
        }
      />
    );
  }
  // Removing this machine's copy brings config.yaml's version back; a new key drops the old draft.
  return (
    <ProjectEditor
      key={`${root}:${project.origin}`}
      project={project}
      tools={list.data.tools}
      gitExcludeDefault={list.data.gitExclude ?? false}
      mcp={mcp.data}
      hooks={hooks.data}
      hooksError={hooks.error?.message}
    />
  );
}

function ProjectEditor({
  project,
  tools,
  gitExcludeDefault,
  mcp,
  hooks,
  hooksError,
}: {
  project: ProjectRow;
  tools: ProjectList['tools'];
  gitExcludeDefault: boolean;
  mcp: MCPList | undefined;
  hooks: HookInventory | undefined;
  hooksError?: string;
}) {
  const t = useT();
  const navigate = useNavigate();
  const extras = useExtrasDiffQuery();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [params] = useSearchParams();
  const targets = useQuery({
    queryKey: queryKeys.targets.projects,
    queryFn: () => api.listTargets('projects'),
    staleTime: staleTimes.targets,
  });
  // Declared tools do not always generate a target (for example, an agents-only Pi project).
  const hasTarget = (tool: string) =>
    project.targets.includes(tool) &&
    Boolean(targets.data?.targets.some((target) => target.name === `${project.name}@${tool}`));
  // Pi and Oh My Pi both switch their extensions here. With both, the tab picks one.
  const extensionTools = (['pi', 'omp'] as const).filter(hasTarget);
  const [extensionTool, setExtensionTool] = useState<'pi' | 'omp'>('pi');
  const shownExtensionTool = extensionTools.includes(extensionTool)
    ? extensionTool
    : extensionTools[0];
  const shownTabs = TABS.filter((x) => x !== 'extensions' || extensionTools.length > 0);
  const tab = shownTabs.find((x) => x === params.get('tab')) ?? 'skills';
  const available = useAvailableTargetsQuery();
  const common = (available.data?.targets ?? [])
    .filter((a) => a.installed || a.detected)
    .map((a) => a.name);

  const saved = {
    targets: project.targets,
    skills: project.skills,
    agents: project.agents,
    gitExclude: project.gitExclude ?? null,
  };
  const [draft, setDraft] = useState(saved);
  const [saving, setSaving] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [sourceUnavailable, setSourceUnavailable] = useState('');
  const [busy, setBusy] = useState(false);
  const [syncing, setSyncing] = useState(false);
  const dirty = JSON.stringify(draft) !== JSON.stringify(saved);
  // Skills and agents may both be off: the project still holds its extras, MCP and hooks.
  const canSave = dirty && draft.targets.length > 0;

  const agent = tab === 'agents';
  const resource = agent ? draft.agents : draft.skills;
  const setResource = (next: ProjectResource | null) =>
    setDraft(agent ? { ...draft, agents: next } : { ...draft, skills: next });
  const agentTools = draft.targets.filter((x) => tools.find((tool) => tool.name === x)?.agentsPath);
  // ponytail: one tool stands in for the project. A skill whose `targets:` names another tool can differ per folder.
  const previewTool = (agent ? agentTools[0] : undefined) ?? draft.targets[0];

  const [filters, setFilters] = useState(draft);
  useEffect(() => {
    const id = setTimeout(() => setFilters(draft), 400);
    return () => clearTimeout(id);
  }, [draft]);
  const preview = useQuery({
    queryKey: queryKeys.syncMatrixPreview(
      project.name,
      previewTool,
      filters.skills,
      filters.agents,
    ),
    queryFn: () =>
      api.previewSyncMatrix(
        `${project.name}@${previewTool}`,
        filters.skills?.include ?? [],
        filters.skills?.exclude ?? [],
        filters.agents?.include ?? [],
        filters.agents?.exclude ?? [],
      ),
    placeholderData: keepPreviousData,
    enabled: Boolean(previewTool) && Boolean(resource) && !OTHER_TABS.includes(tab),
  });
  const entries = (preview.data?.entries ?? []).filter(
    (e) => (e.kind === 'agent') === agent && e.status !== 'na',
  );
  // The filters of this kind the shown rows were computed for; a placeholder is the last ones' rows.
  const loadedFilters = agent ? filters.agents : filters.skills;
  const previewKey =
    preview.data && !preview.isPlaceholderData && loadedFilters
      ? JSON.stringify([loadedFilters.include, loadedFilters.exclude])
      : null;

  const refresh = () => void invalidate(queryClient, 'projectChanged');
  const save = async () => {
    setSaving(true);
    try {
      // The save replaces the whole entry, so the custom name this page does not edit goes back too.
      await api.saveProject({
        root: project.root,
        name: project.customName ?? '',
        ...draft,
        create: !project.declared,
      });
      refresh();
      toast(t('projects.saved', { name: project.name }), 'success');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setSaving(false);
    }
  };
  const mcpEntry = mcp?.source.projects?.[project.path];
  const hooksEntry = hooks?.source.projects?.[project.path];
  const remove = async (alsoShared: boolean) => {
    setBusy(true);
    try {
      const sharedStays = await removeProject(
        project,
        { mcp: Boolean(mcpEntry), hooks: Boolean(hooksEntry) },
        alsoShared,
        sourceUnavailable !== '',
      );
      refresh();
      if (sharedStays) {
        // The config.yaml version applies again, so the page stays.
        toast(t('projects.removedLocal', { name: project.name }), 'success');
        setRemoving(false);
        setBusy(false);
        return;
      }
      toast(t('projects.removed', { name: project.name }), 'success');
      void navigate('/projects');
    } catch (e) {
      if (e instanceof ApiError && e.code === 'source_unavailable')
        setSourceUnavailable(String(e.params?.path));
      else toast((e as Error).message, 'error');
      setBusy(false);
    }
  };
  const manageHooks = async () => {
    setBusy(true);
    try {
      await hooksApi.save({ project: project.path });
      refresh();
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
    }
  };
  const manageMCP = async () => {
    setBusy(true);
    try {
      const clients = projectMCPClients(project.targets);
      await mcpApi.save({
        project: project.path,
        settings: { targets: clients.length > 0 ? clients : undefined },
      });
      refresh();
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
    }
  };

  const tabs = (
    <Tabs aria-label={project.name}>
      {shownTabs.map((x) => (
        <TabLink key={x} to={x === 'skills' ? '?' : `?tab=${x}`} replace on={tab === x}>
          {LABEL[x]}
        </TabLink>
      ))}
    </Tabs>
  );
  const health = projectHealth(
    project,
    targets.data?.targets ?? [],
    mcp,
    hooks,
    extras.data?.extras,
  );

  return (
    <div className="ss-map-host animate-page-in">
      <PageHeader
        crumbs={[{ label: t('projects.title'), to: '/projects' }, { label: project.name }]}
        title={project.name}
        subtitle={
          <bdi dir="ltr" className="font-mono">
            {shortenHome(project.path)}
          </bdi>
        }
        actions={
          <>
            <Button variant="secondary" onClick={() => setSyncing(true)} disabled={project.missing}>
              <RefreshCw size={16} />
              {t('projects.sync.button')}
              {health.state === 'pending' && (
                <span
                  className="size-2 rounded-full bg-warn"
                  role="img"
                  aria-label={t(plural('projects.note.pending', health.count), {
                    count: health.count,
                  })}
                />
              )}
            </Button>
            {tab === 'skills' && project.skills && previewTool && (
              <Link
                to={`/context?target=${encodeURIComponent(`${project.name}@${previewTool}`)}`}
                className="ss-btn ghost"
              >
                {t('analyze.open')}
              </Link>
            )}
            <Button
              variant="ghost"
              onClick={() => {
                setSourceUnavailable('');
                setRemoving(true);
              }}
            >
              {t('projects.remove')}
            </Button>
            {!OTHER_TABS.includes(tab) && (
              <Button variant="primary" onClick={save} loading={saving} disabled={!canSave}>
                {t('common.save')}
              </Button>
            )}
          </>
        }
      />

      <div className="mb-6 flex flex-col gap-3 empty:hidden">
        {project.missing && (
          <div className="ss-note bad">
            <span className="flex-1">{t('projects.note.missing')}</span>
          </div>
        )}
        {project.hasOwnConfig && (
          <div className="ss-note warn">
            <span className="flex-1">{t('projects.note.ownConfig')}</span>
          </div>
        )}
      </div>

      <div className="mb-7">{tabs}</div>

      {tab === 'extensions' ? (
        <div className="flex flex-col gap-5">
          {extensionTools.length > 1 && (
            <SegmentedControl
              value={shownExtensionTool ?? 'pi'}
              onChange={setExtensionTool}
              options={[
                { value: 'pi', label: 'Pi' },
                { value: 'omp', label: 'Oh My Pi' },
              ]}
              className="self-start"
            />
          )}
          {shownExtensionTool === 'omp' ? (
            <TargetOmpExtensions name={`${project.name}@omp`} />
          ) : (
            <TargetPiExtensions name={`${project.name}@pi`} />
          )}
        </div>
      ) : tab === 'extras' ? (
        <ProjectExtrasTab project={project} />
      ) : tab === 'hooks' ? (
        hooksError ? (
          <div className="ss-note bad">
            <span className="flex-1 whitespace-pre-wrap">{hooksError}</span>
          </div>
        ) : hooks && hooksEntry ? (
          <HooksScope
            data={hooks}
            project={project.path}
            tools={project.targets}
            onRemoved={
              project.declared || mcpEntry
                ? undefined
                : // Only hooks.projects named this folder, so it is gone from the list.
                  () => void navigate('/projects')
            }
          />
        ) : (
          <EmptyState
            icon={Webhook}
            title={t('projects.hooks.emptyTitle')}
            description={t('projects.hooks.emptyDescription')}
            action={
              <Button variant="primary" onClick={() => void manageHooks()} loading={busy}>
                {t('projects.hooks.manage')}
              </Button>
            }
          />
        )
      ) : tab === 'mcp' ? (
        mcp && mcpEntry ? (
          <MCPProjectView
            data={mcp}
            root={project.path}
            offered={mcpTargets.filter((x) => mcp.paths[x])}
            onChanged={refresh}
            onRemoved={
              project.declared || hooksEntry
                ? refresh
                : () => {
                    refresh();
                    void navigate('/projects');
                  }
            }
          />
        ) : (
          <EmptyState
            icon={Plug}
            title={t('projects.mcp.emptyTitle')}
            description={t('projects.mcp.emptyDescription')}
            action={
              <Button variant="primary" onClick={() => void manageMCP()} loading={busy}>
                {t('projects.mcp.manage')}
              </Button>
            }
          />
        )
      ) : (
        <ProjectResourceTab
          key={tab}
          kind={agent ? 'agent' : 'skill'}
          resource={resource}
          onToggle={() =>
            setResource(resource ? null : ((agent ? saved.agents : saved.skills) ?? EVERYTHING))
          }
          onChange={setResource}
          entries={entries}
          preview={{
            loaded: Boolean(preview.data),
            loading: preview.isPending && Boolean(previewTool),
            error: preview.error,
          }}
          previewKey={previewKey}
          tools={tools}
          common={common}
          targets={draft.targets}
          onTargets={(next) => setDraft({ ...draft, targets: next })}
          gitExclude={draft.gitExclude ?? gitExcludeDefault}
          onGitExclude={(on) =>
            // Back at the default with nothing saved, the project keeps following it.
            setDraft({
              ...draft,
              gitExclude: on === gitExcludeDefault && saved.gitExclude === null ? null : on,
            })
          }
          health={health}
          dirty={dirty}
          onSync={() => setSyncing(true)}
          syncDisabled={project.missing}
          disabled={saving}
        />
      )}

      <ProjectSyncDialog
        open={syncing}
        onClose={() => setSyncing(false)}
        project={project}
        targets={targets.data?.targets}
      />

      {removing && (
        <RemoveProjectDialog
          project={project}
          keeps={{ mcp: Boolean(mcpEntry), hooks: Boolean(hooksEntry) }}
          loading={busy}
          unavailable={sourceUnavailable}
          onCancel={() => setRemoving(false)}
          onConfirm={(alsoShared) => void remove(alsoShared)}
        />
      )}
    </div>
  );
}
