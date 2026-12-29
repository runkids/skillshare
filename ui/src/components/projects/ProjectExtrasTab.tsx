import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { FolderPlus, Plus, Workflow } from 'lucide-react';
import { api } from '../../api/client';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import { invalidate } from '../../lib/queryEvents';
import { shortenHome } from '../../lib/paths';
import { useT } from '../../i18n';
import Button from '../Button';
import EmptyState from '../EmptyState';
import { PageSkeleton } from '../Skeleton';
import { AddExtraDialog } from '../extras/AddExtraDialog';
import ExtrasList from '../extras/ExtrasList';
import ExtrasMapDialog from '../extras/ExtrasMapDialog';
import MonoText, { marked } from '../extras/MonoText';
import { useExtrasEnv } from '../extras/useExtrasEnv';
import type { ProjectRow } from './projectView';

/** The extras a project declares: files and folders that sync writes into its folder. */
export default function ProjectExtrasTab({ project }: { project: ProjectRow }) {
  const t = useT();
  const queryClient = useQueryClient();
  const { extensions, known, sharedDir } = useExtrasEnv();
  const [adding, setAdding] = useState(false);
  const [map, setMap] = useState<{ start?: string } | null>(null);
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.extras,
    queryFn: () => api.listExtras(),
    staleTime: staleTimes.extras,
  });
  if (isPending) return <PageSkeleton />;
  if (error)
    return (
      <div className="ss-note bad">
        <span className="flex-1">{error.message}</span>
      </div>
    );

  const mine = data.extras.filter((e) => e.project === project.name);
  const add = (
    <Button
      variant="primary"
      size="sm"
      onClick={() => setAdding(true)}
      disabled={!project.declared}
    >
      <Plus size={14} />
      {t('extras.addExtra')}
    </Button>
  );

  return (
    <>
      {!project.declared && (
        <div className="ss-note inf mb-4">
          <span className="flex-1">{t('extras.project.notDeclared')}</span>
        </div>
      )}
      {mine.length === 0 ? (
        <EmptyState
          icon={FolderPlus}
          title={t('extras.project.emptyTitle')}
          description={t('extras.project.emptyDescription')}
          action={add}
        />
      ) : (
        <div className="flex flex-col gap-4">
          <div className="flex items-center gap-4">
            <p className="flex-1 text-[13px] text-ink-2">
              <MonoText
                text={t(
                  'extras.project.intro',
                  marked({ path: shortenHome(project.path) }, ['path']),
                )}
              />
            </p>
            <Button variant="secondary" size="sm" onClick={() => setMap({})}>
              <Workflow size={14} />
              {t('extras.map.title')}
            </Button>
            {add}
          </div>
          <ExtrasList
            extras={mine}
            project={{ name: project.name, path: project.path }}
            onMap={(extra) => setMap({ start: extra.name })}
          />
        </div>
      )}
      {map && (
        <ExtrasMapDialog
          extras={mine}
          known={known}
          project={{ name: project.name, path: project.path }}
          start={map.start}
          onClose={() => setMap(null)}
        />
      )}
      {adding && (
        <AddExtraDialog
          project={{ name: project.name, path: project.path }}
          extensions={extensions}
          known={known}
          sharedDir={sharedDir}
          folders={[]}
          onClose={() => setAdding(false)}
          onCreated={() => {
            setAdding(false);
            void invalidate(queryClient, 'projectExtrasChanged');
          }}
        />
      )}
    </>
  );
}
