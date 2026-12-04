import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Input } from '../Input';
import { useToast } from '../Toast';
import { invalidate } from '../../lib/queryEvents';
import { folderSuggestions } from '../../lib/sourceSuggestions';
import { useSkillsQuery } from '../../hooks/useSharedQueries';
import SourceSuggestInput from '../SourceSuggestInput';

export default function LinkFolderDialog({ onClose }: { onClose: () => void }) {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const {
    data,
    isPending,
    error: configError,
  } = useQuery({ queryKey: queryKeys.config, queryFn: api.getConfig });
  // /config returns the current mode's Go config, with exported field names.
  const following = Boolean(
    (data?.config as { FollowSourceLinks?: boolean } | undefined)?.FollowSourceLinks,
  );
  const { data: skillsData } = useSkillsQuery();
  const usedFolders = useMemo(
    () =>
      folderSuggestions(
        skillsData?.sourceLinks ?? [],
        (skillsData?.resources ?? []).filter((r) => r.kind === 'skill'),
      ),
    [skillsData],
  );
  const [path, setPath] = useState('');
  const [name, setName] = useState('');
  const [enable, setEnable] = useState(false);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState('');
  const title = t('sourceLinks.title');

  const submit = async () => {
    if (!path.trim() || saving || isPending || configError) return;
    setSaving(true);
    setFailure('');
    try {
      const res = await api.createSourceLink({
        path: path.trim(),
        ...(name.trim() ? { name: name.trim() } : {}),
        enable: !following && enable,
      });
      await invalidate(queryClient, 'sourceLinked');
      toast(t('sourceLinks.created'), 'success');
      if (res.warning) toast(res.warning, 'warning');
      if (!following && !enable) toast(t('sourceLinks.notFollowing'), 'info');
      onClose();
    } catch (err) {
      setFailure((err as Error).message);
      setSaving(false);
    }
  };

  return (
    <DialogShell open onClose={onClose} padding="none" preventClose={saving} ariaLabel={title}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
      >
        <DialogHeader
          title={title}
          subtitle={t('sourceLinks.description')}
          onClose={onClose}
          closeDisabled={saving}
        />
        <div className="db flex flex-col gap-4">
          <div className="ss-fld">
            <label htmlFor="link-folder-path">{t('sourceLinks.path')}</label>
            <span className="ss-inp font-mono">
              <SourceSuggestInput
                id="link-folder-path"
                autoFocus
                value={path}
                suggestions={usedFolders}
                countLabel={(n) =>
                  t(n === 1 ? 'resources.count.skill' : 'resources.count.skills', { count: n })
                }
                onChange={setPath}
                onPick={(row) => setPath(row.value)}
                disabled={saving}
                autoComplete="off"
                spellCheck={false}
              />
            </span>
          </div>
          <Input
            label={t('sourceLinks.name')}
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={saving}
            autoComplete="off"
            spellCheck={false}
          />
          <p className="text-xs text-ink-3">{t('sourceLinks.nameHint')}</p>
          {data && !following && (
            <Checkbox
              label={t('sourceLinks.enable')}
              checked={enable}
              onChange={setEnable}
              disabled={saving}
            />
          )}
          {(failure || configError) && (
            <div className="ss-note bad" role="alert">
              {failure || configError?.message}
            </div>
          )}
        </div>
        <div className="df">
          <span className="flex-1" />
          <Button type="button" variant="ghost" size="sm" onClick={onClose} disabled={saving}>
            {t('common.cancel')}
          </Button>
          <Button
            type="submit"
            variant="primary"
            size="sm"
            loading={saving}
            disabled={!path.trim() || isPending || Boolean(configError)}
          >
            {title}
          </Button>
        </div>
      </form>
    </DialogShell>
  );
}
