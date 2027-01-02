import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { pluginsApi, type PluginCopy } from '../../api/plugins';
import { formatSize, plural, useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Spinner from '../Spinner';
import { useToast } from '../Toast';

/** Previews the plugin copies nothing uses any more and moves them to the trash. */
export default function PluginCopiesDialog({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const { data, error, isFetching, refetch } = useQuery({
    queryKey: queryKeys.pluginCopies,
    queryFn: ({ signal }) => pluginsApi.copies(signal),
    enabled: open,
    // What was unused a moment ago may be installed now, so every opening asks again.
    staleTime: 0,
    gcTime: 0,
  });
  const move = useMutation({
    mutationFn: (names: string[]) => pluginsApi.pruneCopies(names),
    onSuccess: ({ result }, names) => {
      const moved = result.removed.filter((c) => !c.error).length;
      void invalidate(queryClient, 'trashChanged');
      if (moved > 0) toast(t(plural('pluginCopies.moved', moved), { count: moved }), 'success');
      // The rest failed or came into use since the preview: show where things stand now.
      if (moved < names.length) void refetch();
      else close();
    },
    onError: (e: Error) => toast(e.message, 'error'),
  });
  const failed = move.data?.result.removed.filter((c) => c.error) ?? [];
  const close = () => {
    move.reset();
    onClose();
  };

  const unused = data?.removed ?? [];
  const ready = !!data && !isFetching;
  return (
    <DialogShell
      open={open}
      onClose={close}
      maxWidth="xl"
      padding="none"
      preventClose={move.isPending}
      ariaLabel={t('pluginCopies.title')}
    >
      <DialogHeader title={t('pluginCopies.title')} />
      <div className="db flex flex-col gap-4 overflow-y-auto">
        {error ? (
          <div className="ss-note bad">
            <span className="flex-1">{error.message}</span>
          </div>
        ) : !ready ? (
          <div className="flex items-center gap-2 text-ink-2" role="status">
            <Spinner size="sm" />
            {t('pluginCopies.loading')}
          </div>
        ) : (
          <>
            {failed.length > 0 && (
              <div className="ss-note bad">
                <div className="min-w-0 flex-1 break-words">
                  {t('pluginCopies.failed', { count: failed.length })}
                  {failed.map((c) => (
                    <div key={c.name} className="text-[13px]">
                      {c.plugin || c.name}: {c.error}
                    </div>
                  ))}
                </div>
              </div>
            )}
            <p className="text-ink-2">
              {t(unused.length > 0 ? 'pluginCopies.intro' : 'pluginCopies.none')}
            </p>
            {unused.length > 0 && (
              <div className="ss-list shrink-0">
                {unused.map((c) => (
                  <div key={c.name} className="ss-r">
                    <span className="nm m min-w-0 truncate">{c.plugin || c.name}</span>
                    <span
                      dir="ltr"
                      className="min-w-0 flex-1 basis-0 truncate text-[13px] text-ink-3 rtl:text-right"
                      title={c.path}
                    >
                      {shortenHome(c.source ?? '')}
                    </span>
                    <span className="shrink-0 text-[13px] text-ink-2">
                      {formatSize(c.bytes, locale)}
                    </span>
                  </div>
                ))}
              </div>
            )}
            {data.kept.length > 0 && (
              <div className="text-[13px] text-ink-2">
                <b className="font-medium text-ink">
                  {t('pluginCopies.kept', { count: data.kept.length })}
                </b>
                <ul className="mt-1 flex flex-col gap-1">
                  {keptGroups(data.kept).map(({ copy, plugins }) => (
                    <li key={`${copy.reason} ${copy.detail}`} className="break-words">
                      {t(`pluginCopies.reason.${copy.reason}`, {
                        detail: shortenHome(copy.detail ?? ''),
                        target: copy.target ?? 'omp',
                      })}
                      <span className="text-ink-3"> · {plugins.join(', ')}</span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={close} disabled={move.isPending}>
          {t(ready && unused.length > 0 ? 'common.cancel' : 'common.close')}
        </Button>
        {ready && !error && unused.length > 0 && (
          <Button
            variant="primary"
            loading={move.isPending}
            onClick={() => move.mutate(unused.map((c) => c.name))}
          >
            {t('pluginCopies.move', { size: formatSize(data.bytes, locale) })}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}

/** One line per reason, naming each plugin once with how many of its copies stay for it. */
function keptGroups(kept: PluginCopy[]) {
  const groups = new Map<string, PluginCopy[]>();
  for (const c of kept) {
    const key = `${c.reason} ${c.detail ?? ''}`;
    groups.set(key, [...(groups.get(key) ?? []), c]);
  }
  return [...groups.values()].map((copies) => {
    const counts = new Map<string, number>();
    for (const c of copies) {
      const name = c.plugin || c.name;
      counts.set(name, (counts.get(name) ?? 0) + 1);
    }
    return {
      copy: copies[0],
      plugins: [...counts].map(([name, n]) => (n > 1 ? `${name} ×${n}` : name)),
    };
  });
}
