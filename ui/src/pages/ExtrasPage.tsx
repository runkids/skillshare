import { useEffect, useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Plus, Workflow } from 'lucide-react';
import { api } from '../api/client';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { useAppContext } from '../context/AppContext';
import Button from '../components/Button';
import MemoryActions from '../components/memory/MemoryActions';
import MemoryNotes from '../components/memory/MemoryNotes';
import type { MemoryDialog } from '../components/memory/memoryDialog';
import EmptyState from '../components/EmptyState';
import ExtrasPicture from '../components/extras/ExtrasPicture';
import { ReadingPathDialog } from '../components/ReadingPath';
import PageHeader from '../components/PageHeader';
import { PageSkeleton } from '../components/Skeleton';
import { useT } from '../i18n';
import ProjectInstructions from '../components/instructions/ProjectInstructions';
import SharedInstructions from '../components/instructions/SharedInstructions';
import { isAgentsExtra } from '../components/instructions/instructionsView';
import { AddExtraDialog, type FilePrefill } from '../components/extras/AddExtraDialog';
import ExtrasList from '../components/extras/ExtrasList';
import ExtrasMapDialog from '../components/extras/ExtrasMapDialog';
import { useExtrasEnv } from '../components/extras/useExtrasEnv';
import { shortenHome } from '../lib/paths';
import { invalidate } from '../lib/queryEvents';
import Tabs, { TabLink } from '../components/Tabs';

export default function ExtrasPage() {
  const { isProjectMode, projectRoot } = useAppContext();
  const t = useT();
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const tab =
    params.get('tab') === 'memory'
      ? 'memory'
      : params.get('tab') === 'instructions'
        ? 'instructions'
        : 'folders';
  const [memoryDialog, setMemoryDialog] = useState<MemoryDialog | null>(null);
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.extras,
    queryFn: () => api.listExtras(),
    staleTime: staleTimes.extras,
  });
  const hasProjectExtras = (data?.extras ?? []).some((e) => e.project);
  // Resolves a project's name to the folder its page is addressed by.
  const { data: projectList } = useQuery({
    queryKey: queryKeys.projects,
    queryFn: () => api.listProjects(),
    staleTime: staleTimes.targets,
    enabled: hasProjectExtras,
  });
  const { extensions, known, sharedDir } = useExtrasEnv();
  // Folders of single-file extras directly inside sharedDir, offered when adding another file
  const sharedFolders = useMemo(() => {
    const parent = sharedDir.replace(/[\\/]+$/, '');
    const dirs = (data?.extras ?? [])
      .filter((e) => e.file)
      .map((e) => e.source_dir.replace(/[\\/]+$/, ''));
    return [
      ...new Set(
        dirs
          .filter((d) => d.replace(/[\\/][^\\/]*$/, '') === parent)
          .map((d) => d.slice(parent.length + 1)),
      ),
    ];
  }, [data, sharedDir]);

  // ?add=file&target=<folder>&file=<name> opens Add extra ready to share that file.
  const [prefill, setPrefill] = useState<FilePrefill | null>(() => {
    const target = params.get('target') ?? '';
    const file = params.get('file') ?? '';
    return params.get('add') === 'file' && file ? { file, target } : null;
  });
  const [showAdd, setShowAdd] = useState(prefill !== null);
  const prefillInUrl = params.get('add') === 'file';
  useEffect(() => {
    if (!prefillInUrl) return;
    setParams(
      (prev) => {
        const p = new URLSearchParams(prev);
        ['add', 'target', 'file'].forEach((k) => p.delete(k));
        return p;
      },
      { replace: true },
    );
  }, [prefillInUrl, setParams]);
  const [creatingShared, setCreatingShared] = useState(false);
  const [path, setPath] = useState(false);
  // The relation map: null is closed, and an extra's name opens it there.
  const [map, setMap] = useState<{ start?: string } | null>(null);

  // Shared AGENTS.md files have their own tab.
  const extras = (data?.extras ?? []).filter((e) => e.project || !isAgentsExtra(e));
  // A project's extras have their own map, on the project's page.
  const mapped = extras.filter((e) => !e.project);
  const sharedCount = (data?.extras ?? []).length - extras.length;

  return (
    <div className="animate-page-in">
      <PageHeader
        title={t('extras.title')}
        subtitle={t(isProjectMode ? 'extras.subtitle.project' : 'extras.subtitle.global')}
        actions={
          tab === 'folders' ? (
            <>
              {mapped.length > 0 && (
                <Button variant="secondary" onClick={() => setMap({})}>
                  <Workflow size={15} />
                  {t('extras.map.title')}
                </Button>
              )}
              <Button variant="primary" onClick={() => setShowAdd(true)}>
                <Plus size={15} />
                {t('extras.addExtra')}
              </Button>
            </>
          ) : tab === 'instructions' ? (
            <Button variant="primary" onClick={() => setCreatingShared(true)}>
              <Plus size={15} />
              {t(isProjectMode ? 'instructions.projectShared.new' : 'instructions.shared.new')}
            </Button>
          ) : (
            <MemoryActions onOpen={setMemoryDialog} />
          )
        }
      />

      <Tabs className="mb-7" aria-label={t('extras.tabs')}>
        <TabLink to="?" replace on={tab === 'folders'}>
          {t('extras.tab.folders')}
        </TabLink>
        <TabLink to="?tab=instructions" replace on={tab === 'instructions'}>
          {t('extras.tab.instructions')}
        </TabLink>
        <TabLink to="?tab=memory" replace on={tab === 'memory'}>
          {t('memory.title')}
        </TabLink>
      </Tabs>

      {/* The global tab says both beside the file it shows. */}
      {tab === 'instructions' && isProjectMode && (
        <div className="mb-4 flex min-h-[30px] flex-wrap items-center gap-x-3 gap-y-1">
          <h2 className="ss-h2">{t('extras.tab.instructions')}</h2>
          <span className="text-[13px] text-ink-2">
            {t('readingPath.scope.project', { path: shortenHome(projectRoot ?? '') })}
          </span>
          <Button variant="ghost" size="sm" className="ms-auto" onClick={() => setPath(true)}>
            {t('readingPath.title')}
          </Button>
        </div>
      )}
      {path && <ReadingPathDialog page="instructions" onClose={() => setPath(false)} />}
      {tab === 'memory' ? (
        <MemoryNotes dialog={memoryDialog} setDialog={setMemoryDialog} />
      ) : tab === 'instructions' ? (
        isProjectMode ? (
          <ProjectInstructions creating={creatingShared} setCreating={setCreatingShared} />
        ) : (
          <SharedInstructions creating={creatingShared} setCreating={setCreatingShared} />
        )
      ) : isPending ? (
        <PageSkeleton />
      ) : error ? (
        <div className="ss-note bad">
          <span className="flex-1">{error.message}</span>
        </div>
      ) : extras.length === 0 ? (
        <EmptyState
          picture={<ExtrasPicture />}
          title={t(sharedCount > 0 ? 'extras.empty.foldersTitle' : 'extras.empty.title')}
          pictureText={t('extras.empty.description')}
          description={
            sharedCount > 0
              ? t(
                  isProjectMode
                    ? 'extras.empty.sharedElsewhereProject'
                    : 'extras.empty.sharedElsewhere',
                  { count: sharedCount },
                )
              : undefined
          }
          action={
            <Button variant="primary" onClick={() => setShowAdd(true)}>
              <Plus size={15} />
              {t('extras.addExtra')}
            </Button>
          }
        />
      ) : (
        <>
          <ExtrasList
            extras={extras}
            projects={projectList?.projects}
            onMap={(extra) => setMap({ start: extra.name })}
          />
          <p className="mt-6 text-[13px] leading-relaxed text-ink-3">
            {t('extras.footnote')}{' '}
            <Link to="/config?tab=extensions" className="text-ink-2 hover:text-ink">
              {t('extras.footnoteLink')}
            </Link>
          </p>
        </>
      )}

      {map && (
        <ExtrasMapDialog
          extras={mapped}
          known={known}
          start={map.start}
          elsewhere={hasProjectExtras}
          onClose={() => setMap(null)}
        />
      )}
      {showAdd && (
        <AddExtraDialog
          onClose={() => {
            setShowAdd(false);
            setPrefill(null);
          }}
          onCreated={(agents) => {
            setShowAdd(false);
            setPrefill(null);
            void invalidate(queryClient, 'extrasChanged');
            if (agents) setParams({ tab: 'instructions' }, { replace: true });
          }}
          extensions={extensions}
          known={known}
          sharedDir={sharedDir}
          folders={sharedFolders}
          initial={prefill ?? undefined}
        />
      )}
    </div>
  );
}
