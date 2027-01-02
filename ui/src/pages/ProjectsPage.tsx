import { targetDisplay } from '../lib/targetDisplay';
import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowRight, ChevronRight, Folder, HardDrive, Plus } from 'lucide-react';
import { api, type ProjectList } from '../api/client';
import AgentStack from '../components/AgentStack';
import Button from '../components/Button';
import ConfirmDialog from '../components/ConfirmDialog';
import EmptyState from '../components/EmptyState';
import PageHeader from '../components/PageHeader';
import SourcePicture from '../components/SourcePicture';
import { PageSkeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import AddProjectDialog from '../components/projects/AddProjectDialog';
import {
  projectHealth,
  projectRows,
  projectUrl,
  type ProjectRow,
} from '../components/projects/projectView';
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

const TONE = {
  missing: 'bad',
  conflict: 'warn',
  pending: 'warn',
  synced: 'ok',
  idle: 'off',
} as const;
const STACK = 6;

export default function ProjectsPage() {
  const t = useT();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const list = useQuery({
    queryKey: queryKeys.projects,
    queryFn: () => api.listProjects(),
    staleTime: staleTimes.targets,
  });
  const targets = useQuery({
    queryKey: queryKeys.targets.projects,
    queryFn: () => api.listTargets('projects'),
    staleTime: staleTimes.targets,
  });
  const mcp = useMcpQuery();
  const hooks = useHooksQuery();
  const extras = useExtrasDiffQuery();
  const available = useAvailableTargetsQuery();
  const [adding, setAdding] = useState(false);
  const [converting, setConverting] = useState<ProjectList['convertible'][number] | null>(null);
  const [busy, setBusy] = useState(false);

  if (list.isPending) return <PageSkeleton />;

  const rows = projectRows(list.data, mcp.data, hooks.data);
  const convertible = list.data?.convertible ?? [];
  const common = (available.data?.targets ?? [])
    .filter((a) => a.installed || a.detected)
    .map((a) => a.name);

  const content = (p: ProjectRow) => {
    const mine = (targets.data?.targets ?? []).filter((tg) => tg.project === p.path);
    const skills = Math.max(0, ...mine.map((tg) => tg.expectedSkillCount));
    const agents = Math.max(0, ...mine.map((tg) => tg.agentExpectedCount ?? 0));
    const project = mcp.data?.source.projects?.[p.path];
    // Its own servers and the shared ones it uses.
    const servers = Object.keys(project?.servers ?? {}).length + (project?.use?.length ?? 0);
    const hookCount = Object.keys(hooks.data?.source.projects?.[p.path]?.entries ?? {}).length;
    const filtered = (p.skills?.include.length ?? 0) + (p.skills?.exclude.length ?? 0) > 0;
    return (
      [
        p.skills &&
          t(filtered ? plural('projects.content.skills', skills) : 'projects.content.allSkills', {
            count: skills,
          }),
        p.agents && t(plural('projects.content.agents', agents), { count: agents }),
        mcp.data?.source.projects?.[p.path] &&
          (servers > 0 ? t('projects.content.mcp', { count: servers }) : 'MCP'),
        hooks.data?.source.projects?.[p.path] &&
          (hookCount > 0 ? t('projects.content.hooks', { count: hookCount }) : 'Hooks'),
        p.extras?.length &&
          t(plural('projects.content.extras', p.extras.length), { count: p.extras.length }),
      ]
        .filter(Boolean)
        .join(' · ') || t('projects.content.none')
    );
  };

  const convert = async () => {
    if (!converting) return;
    setBusy(true);
    try {
      await api.convertProject(converting.root);
      void invalidate(queryClient, 'targetsChanged');
      toast(t('projects.convert.done', { name: shortenHome(converting.root) }), 'success');
      setConverting(null);
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
    }
  };

  const addButton = (
    <Button variant="primary" onClick={() => setAdding(true)}>
      <Plus size={15} />
      {t('projects.add.title')}
    </Button>
  );

  return (
    <div className="animate-page-in">
      <PageHeader
        title={t('projects.title')}
        subtitle={t('projects.subtitle')}
        actions={addButton}
      />

      {list.error ? (
        <div className="ss-note bad">
          <span className="flex-1">{list.error.message}</span>
        </div>
      ) : rows.length === 0 ? (
        <EmptyState
          picture={<SourcePicture kind="projects" />}
          title={t('projects.emptyTitle')}
          pictureText={t('projects.emptyDescription')}
          action={addButton}
        />
      ) : (
        <div className="ss-list @container">
          <div className="ss-lh hidden @4xl:flex">
            <span className="w-[30px]" />
            <span className="flex-1">{t('projects.col.project')}</span>
            <span className="w-[120px]">{t('projects.targets')}</span>
            <span className="w-[270px]">{t('projects.col.content')}</span>
            <span className="w-[130px]">{t('projects.col.status')}</span>
            <span className="w-4" />
          </div>
          {rows.map((p) => {
            const { state, count } = projectHealth(
              p,
              targets.data?.targets ?? [],
              mcp.data,
              hooks.data,
              extras.data?.extras,
            );
            const tools =
              p.targets.length > 0
                ? p.targets
                : (mcp.data?.source.projects?.[p.path]?.targets ?? []);
            return (
              <Link
                key={p.path}
                to={projectUrl(
                  p.path,
                  p.declared
                    ? undefined
                    : hooks.data?.source.projects?.[p.path] && !mcp.data?.source.projects?.[p.path]
                      ? 'hooks'
                      : 'mcp',
                )}
                className="ss-r link !min-h-[56px] flex-wrap gap-y-1 @4xl:flex-nowrap"
              >
                <span className="ss-cat target">
                  <Folder size={16} />
                </span>
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="font-semibold">
                    {p.name}{' '}
                    {p.origin === 'local' && (
                      <span className="ss-tag max-w-full" title={p.originPath}>
                        <HardDrive size={11} className="shrink-0" aria-hidden="true" />
                        <span className="truncate leading-[17px]">
                          {t('projects.origin.local')}
                        </span>
                      </span>
                    )}
                  </span>
                  <bdi
                    dir="ltr"
                    className="max-w-full self-start truncate font-mono text-[12px] text-ink-3"
                    title={p.path}
                  >
                    {shortenHome(p.path)}
                  </bdi>
                </span>
                {/* Narrow: a second line under the name, past the 30px tile and the row gap. */}
                <span className="order-last flex w-full items-center gap-3 pl-[42px] @4xl:order-none @4xl:w-auto @4xl:shrink-0 @4xl:pl-0">
                  <span className="shrink-0 empty:hidden @4xl:w-[120px] @4xl:empty:block">
                    {tools.length > 0 && (
                      <AgentStack
                        targets={tools}
                        max={STACK}
                        title={tools.map(targetDisplay).join(', ')}
                      />
                    )}
                  </span>
                  <span className="min-w-0 flex-1 truncate text-[13px] text-ink-2 @4xl:w-[270px] @4xl:flex-none">
                    {content(p)}
                  </span>
                </span>
                <span className="shrink-0 @4xl:w-[130px]">
                  <span className={`ss-st ${TONE[state]}`}>
                    {t(
                      state === 'conflict'
                        ? plural('projects.state.conflict', count)
                        : `projects.state.${state}`,
                      { count },
                    )}
                  </span>
                </span>
                <ChevronRight size={16} className="shrink-0 text-ink-3" />
              </Link>
            );
          })}
        </div>
      )}

      {convertible.length > 0 && (
        <section className="mt-10">
          <div className="ss-sec">
            <h2 className="ss-h2">{t('projects.convert.heading')}</h2>
            <span className="ss-cnt">{convertible.length}</span>
          </div>
          <div className="ss-list">
            {convertible.map((c) => (
              <div key={c.root} className="ss-r !min-h-[56px]">
                <span className="ss-cat target">
                  <Folder size={16} />
                </span>
                <span className="flex min-w-0 flex-1 flex-col">
                  <bdi
                    dir="ltr"
                    className="max-w-full self-start truncate font-mono text-[13px] font-semibold"
                    title={c.root}
                  >
                    {shortenHome(c.root)}
                  </bdi>
                  <span className="truncate text-[12px] text-ink-3">
                    {t('projects.convert.from', { targets: c.targets.join(', ') })}
                  </span>
                </span>
                <AgentStack
                  targets={c.tools}
                  max={STACK}
                  title={c.tools.map(targetDisplay).join(', ')}
                />
                <Button variant="secondary" size="sm" onClick={() => setConverting(c)}>
                  <ArrowRight size={14} />
                  {t('projects.convert.button')}
                </Button>
              </div>
            ))}
          </div>
          <p className="mt-3 text-[13px] text-ink-3">{t('projects.convert.hint')}</p>
        </section>
      )}

      {adding && list.data && (
        <AddProjectDialog
          tools={list.data.tools}
          common={common}
          defaultStorage={list.data.storage}
          storagePaths={list.data.storagePaths}
          existing={rows.filter((p) => p.declared).map((p) => p.path)}
          onClose={() => {
            setAdding(false);
            // A failure after the write (MCP or hooks) leaves the dialog open on saved projects.
            void invalidate(queryClient, 'projectAdded');
          }}
          onAdded={(root) => {
            setAdding(false);
            void invalidate(queryClient, 'projectAdded');
            toast(t('projects.added', { name: shortenHome(root) }), 'success');
            // The server answers with the saved key; the page is addressed by the absolute folder.
            void api.listProjects().then((fresh) => {
              const added = fresh.projects.find((p) => p.root === root);
              if (added) void navigate(projectUrl(added.path));
            });
          }}
          onScanned={(count) => {
            setAdding(false);
            void invalidate(queryClient, 'projectAdded');
            toast(t(plural('projects.scan.added', count), { count }), 'success');
          }}
        />
      )}
      <ConfirmDialog
        open={Boolean(converting)}
        loading={busy}
        title={t(plural('projects.convert.title', converting?.targets.length), {
          count: converting?.targets.length ?? 0,
        })}
        message={
          <>
            <p dir="ltr" className="font-mono text-[13px] rtl:text-right">
              {converting?.targets.join(', ')} → {shortenHome(converting?.root ?? '')}
            </p>
            <p>{t('projects.convert.keeps')}</p>
            <p>{t('projects.convert.moves')}</p>
          </>
        }
        confirmText={t('projects.convert.button')}
        onCancel={() => setConverting(null)}
        onConfirm={() => void convert()}
      />
    </div>
  );
}
