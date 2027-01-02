import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle } from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { uniq } from '../../lib/uniq';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import HookCode from './HookCode';
import { Mark } from './HookOwnerParts';
import { ownerTitle } from './hooksBoardData';
import { changedLines, eventsText, keepFile } from './hooksCompare';
import type { HookOwner } from './hooksModel';
import { agentOfKey, keyLabel } from './hooksView';

/** What a file holds next to what Skillshare holds, before one of them is kept. */
export default function HooksCompareDialog({
  owner,
  accounts,
  onClose,
  onUseSource,
  onKept,
}: {
  owner: HookOwner;
  accounts: Record<string, string>;
  onClose: () => void;
  /** Goes on to the take-over preview, which writes only after Sync Now. */
  onUseSource: () => void;
  onKept: () => void;
}) {
  const t = useT();
  const cache = useQueryClient();
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const change = owner.conflicts[0];
  const key = change.target;
  const { project, name, entry } = owner;
  const takeover = {
    ...(project && { project }),
    name,
    entry,
    replace: true,
    ...(owner.conflicting.length > 0 && { replaceRows: owner.conflicting.map((h) => h.id) }),
  };
  const preview = useQuery({
    queryKey: queryKeys.hooksSyncPreview(project ?? '', [name, 'compare'], takeover.replaceRows),
    queryFn: () => hooksApi.preview(takeover),
    gcTime: 0,
  });
  const theirs = owner.conflicting.filter((h) => h.key === key);
  // Nothing in the file is surely this hook, so only Skillshare's can be used.
  const [ours, setOurs] = useState(theirs.length === 0);
  const found = useQuery({
    queryKey: queryKeys.hooksImport(project ?? '', key),
    queryFn: () => hooksApi.import({ from: key, ...(project && { root: project }) }),
    enabled: theirs.length > 0,
    gcTime: 0,
  });
  const kept =
    entry && found.data
      ? keepFile(
          entry,
          key,
          found.data,
          theirs.map((h) => h.command),
        )
      : undefined;
  const file = preview.data?.files?.find((f) => f.path === change.path);
  const events = uniq(
    [...owner.hooks, ...owner.conflicting].filter((h) => h.key === key).map((h) => h.event),
  );

  const keep = async () => {
    if (!kept) return;
    setRunning(true);
    setError('');
    try {
      await hooksApi.save({ ...(project && { project }), name, entry: kept, adopt: true });
      void invalidate(cache, 'hooksChanged');
      onKept();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setRunning(false);
    }
  };

  const side = (own: boolean, title: string, text: string, marks: number[]) => (
    <section>
      <label className={`hc-from ${ours === own ? 'on' : ''}`}>
        <input
          type="radio"
          name="hc-from"
          className="sr-only ss-chk-input"
          checked={ours === own}
          onChange={() => setOurs(own)}
        />
        <span className={`ss-chk rad ${ours === own ? 'on' : ''}`} />
        {title}
      </label>
      {preview.isPending ? (
        <CodeSkeleton lines={14} />
      ) : (
        file && <HookCode text={text} lang="json" marks={marks} />
      )}
    </section>
  );
  const before = file ? eventsText(file.before, events) : '';
  const after = file ? eventsText(file.after, events) : '';
  const marks = changedLines(before, after);
  const failed = error || preview.error?.message || found.error?.message;

  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="5xl"
      preventClose={running}
      ariaLabel={ownerTitle(owner)}
    >
      <DialogHeader
        className="sep"
        titleClassName="min-w-0"
        onClose={onClose}
        title={
          <span className="flex min-w-0 items-center gap-x-3 gap-y-1 max-sm:flex-wrap">
            <Mark owner={owner} />
            <span>{ownerTitle(owner)}</span>
            <span className="flex min-w-0 items-center gap-1.5 text-[13px] font-normal text-ink-2">
              <AgentIcon target={agentOfKey(accounts, key)} size={14} />
              {keyLabel(accounts, key)}
              <code
                dir="ltr"
                className="truncate font-mono text-xs text-ink-3 rtl:text-right"
                title={change.path}
              >
                {shortenHome(change.path)}
              </code>
            </span>
          </span>
        }
      />
      <div className="hc-diff">
        {side(false, t('hooks.board.compare.file'), before, marks.del)}
        {side(true, t('hooks.board.compare.ours'), after, marks.add)}
      </div>
      {failed && (
        <div className="ss-note bad mx-5" role="alert">
          <AlertCircle size={16} />
          <span className="flex-1 whitespace-pre-wrap">{failed}</span>
        </div>
      )}
      <div className="df">
        <p role="status" className="min-w-0 flex-1 text-[13px] text-ink-2">
          {ours
            ? t('hooks.board.compare.useNote')
            : kept || found.isFetching
              ? t('hooks.board.compare.keepNote')
              : theirs.length === 0
                ? t('hooks.board.compare.notInFile')
                : t('hooks.board.compare.cannotKeep')}
        </p>
        <Button variant="ghost" onClick={onClose} disabled={running}>
          {t('common.cancel')}
        </Button>
        {ours ? (
          <Button onClick={onUseSource}>{t('hooks.board.compare.use')}</Button>
        ) : (
          <Button loading={running} disabled={!kept} onClick={() => void keep()}>
            {t('hooks.board.compare.keep')}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}
