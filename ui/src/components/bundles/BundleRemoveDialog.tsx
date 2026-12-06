import { useQuery } from '@tanstack/react-query';
import { Plug, Puzzle, Trash2, TriangleAlert } from 'lucide-react';
import { bundlesApi } from '../../api/bundles';
import { plural, useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Spinner from '../Spinner';
import { removalPlan } from './bundleView';
import { useBundleActions } from './useBundles';

/**
 * Asks before removing an unpacked plugin. The list comes from a dry run, so it names exactly
 * what goes; the real removal runs only from the button, once that list has loaded.
 */
export default function BundleRemoveDialog({
  name,
  onClose,
}: {
  name: string;
  onClose: () => void;
}) {
  const t = useT();
  const actions = useBundleActions();
  const preview = useQuery({
    queryKey: queryKeys.bundleRemovePreview(name),
    queryFn: () => bundlesApi.remove(name, true),
    gcTime: 0,
    retry: false,
  });
  const result = preview.data?.result;
  const problem = preview.error?.message ?? (preview.data && !result ? preview.data.failure : '');
  const plan = removalPlan(result?.items ?? []);
  const busy = actions.busy === name;
  const title = t('bundle.manage.removeTitle', { name });

  const confirm = async () => {
    if (await actions.remove(name)) onClose();
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      maxWidth="md"
      padding="none"
      preventClose={busy}
      ariaLabel={title}
    >
      <DialogHeader title={title} />
      <div className="db">
        {preview.isPending && <Spinner size="sm" />}
        {problem && (
          <div className="ss-note bad" role="alert">
            <span className="flex-1 whitespace-pre-wrap">{problem}</span>
          </div>
        )}
        {result && (
          <>
            <div className="ss-list !shadow-none max-h-64 overflow-y-auto">
              {plan.skills.map((skill) => (
                <div key={`skill:${skill}`} className="ss-r !min-h-[42px]">
                  <span className="ss-cat sm skill">
                    <Puzzle size={14} />
                  </span>
                  <span className="nm m flex-1 truncate">{skill}</span>
                </div>
              ))}
              {plan.servers.map((server) => (
                <div key={`mcp:${server}`} className="ss-r !min-h-[42px]">
                  <span className="ss-cat sm mcp">
                    <Plug size={14} />
                  </span>
                  <span className="nm m flex-1 truncate">{server}</span>
                  <span className="shrink-0 text-xs text-ink-3">
                    {t('bundle.manage.leavesServers')}
                  </span>
                </div>
              ))}
            </div>
            {plan.kept.length > 0 && (
              <div className="ss-note warn">
                <TriangleAlert size={16} />
                <div className="flex-1">
                  {t(plural('bundle.manage.keptNote', plan.kept.length), {
                    names: plan.kept.join(', '),
                  })}
                </div>
              </div>
            )}
            <p className="text-[13px] text-ink-2">{t('bundle.manage.removeNote')}</p>
          </>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button variant="danger" disabled={!result} loading={busy} onClick={() => void confirm()}>
          <Trash2 size={15} />
          {t('bundle.manage.remove')}
        </Button>
      </div>
    </DialogShell>
  );
}
