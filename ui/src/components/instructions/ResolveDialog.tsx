import { Fragment } from 'react';
import type { ComponentProps } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import ConfirmDialog from '../ConfirmDialog';
import Spinner from '../Spinner';
import type { Reader } from './instructionsView';
import {
  blockMode,
  blockOf,
  gitDiff,
  instructionsErrorMessage,
  readerUse,
} from './instructionsView';

/** Unchanged lines shown around each change. */
const CONTEXT = 3;

/** Settles an edited file, with what that changes: in the shared file when the edit is kept, else in the edited one. */
export default function ResolveDialog({
  name,
  path,
  reader,
  action,
  dialog,
}: {
  name: string;
  /** Where the shared file is. */
  path: string;
  reader: Reader;
  action: 'collect' | 'reapply';
  dialog: ComponentProps<typeof ConfirmDialog>;
}) {
  const t = useT();
  const { target, location } = reader;
  const edited = useQuery({
    queryKey: target
      ? queryKeys.instructions.restorePreview(name, target.name)
      : queryKeys.instructions.locationRestorePreview(name, location.path),
    queryFn: () =>
      target
        ? api.getSharedRestorePreview(name, target.name)
        : api.getLocationRestorePreview(name, location.path),
    gcTime: 0,
    retry: false,
  });
  const shared = useQuery({
    queryKey: [...queryKeys.instructions.sharedContent(name), 'resolve'],
    queryFn: () => api.getSharedInstructionsContent(name),
    gcTime: 0,
    retry: false,
  });
  const error = edited.error ?? shared.error;
  const ready = edited.data && shared.data && !edited.isFetching && !shared.isFetching;

  const diff = () => {
    const now = edited.data!.current;
    // Only its block is read from a file that holds other content too.
    const theirs = blockMode(readerUse(reader, name).mode) ? blockOf(now, name) : now;
    const ours = shared.data!.content;
    const lines = action === 'collect' ? gitDiff(ours, theirs) : gitDiff(theirs, ours);
    const near = (i: number) =>
      lines.slice(Math.max(0, i - CONTEXT), i + CONTEXT + 1).some((l) => l.kind !== 'same');
    const count = (kind: string) => lines.filter((l) => l.kind === kind).length;
    return (
      <div className="ss-list !shadow-none">
        <div className="ss-lh !normal-case">
          <span className="min-w-0 flex-1 font-mono text-[12.5px] [overflow-wrap:anywhere] text-ink">
            {shortenHome(action === 'collect' ? path : target ? target.path : location.file)}
          </span>
          <span className="shrink-0 font-mono text-[12px]">
            <span className="text-ok">+{count('add')}</span>{' '}
            <span className="text-bad">−{count('del')}</span>
          </span>
        </div>
        <pre className="ss-code !max-h-[340px] !overflow-auto !rounded-none !border-0 !whitespace-pre-wrap [overflow-wrap:anywhere]">
          {lines.map((l, i) => (
            <Fragment key={i}>
              {near(i) ? (
                <span className={l.kind === 'same' ? 'block' : l.kind}>
                  {l.kind === 'add' ? '+ ' : l.kind === 'del' ? '− ' : '  '}
                  {l.text || ' '}
                </span>
              ) : (
                (i === 0 || near(i - 1)) && <span className="block text-ink-3">⋯</span>
              )}
            </Fragment>
          ))}
        </pre>
      </div>
    );
  };

  return (
    <ConfirmDialog
      {...dialog}
      wide
      disabled={!ready && !error}
      message={
        <div className="flex flex-col gap-3">
          <p>{dialog.message}</p>
          {error ? (
            <p role="alert" className="text-[13px] text-bad">
              {instructionsErrorMessage(error, t)}
            </p>
          ) : ready ? (
            diff()
          ) : (
            <Spinner className="self-center" />
          )}
        </div>
      }
    />
  );
}
