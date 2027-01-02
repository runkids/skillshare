import { useQuery } from '@tanstack/react-query';
import { AlertCircle, Pencil, Trash2 } from 'lucide-react';
import { hooksApi, type NativeHook } from '../../api/hooks';
import { ApiError } from '../../api/http';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import { uniq } from '../../lib/uniq';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { CodeSkeleton } from '../Skeleton';
import HookCode from './HookCode';
import { CommandCode, Mark, type OwnerHandlers } from './HookOwnerParts';
import { matchWords, ownerTitle, removableIds, whenOf } from './hooksBoardData';
import { brokenHooks, missingFiles, type HookOwner, type ModelHook } from './hooksModel';
import { fileName, keyLabel } from './hooksView';

const Label = ({ children }: { children: string }) => (
  <span className="text-xs font-semibold text-ink-2">{children}</span>
);

/** One script as it is on this computer, read when the window opens. */
function ScriptFile({ row, path }: { row: NativeHook; path: string }) {
  const t = useT();
  const { data, error, isPending } = useQuery({
    queryKey: queryKeys.hooksNativeFile(row.id, path),
    queryFn: () => hooksApi.nativeFile(row.id, path),
    retry: false,
  });
  if (isPending) return <CodeSkeleton />;
  if (error) {
    const status = error instanceof ApiError ? error.status : 0;
    return (
      <p className="text-[13px] text-ink-2">
        {status === 413
          ? t('hooks.board.read.tooLarge')
          : status === 404
            ? t('hooks.board.read.gone')
            : error.message}
      </p>
    );
  }
  if (data.binary) return <p className="text-[13px] text-ink-2">{t('hooks.board.read.binary')}</p>;
  return <HookCode text={data.content} lang={fileName(path)} />;
}

/** The scripts of one command: what its file on disk holds, or what the source will write. */
function Scripts({ owner, hook }: { owner: HookOwner; hook: ModelHook }) {
  const t = useT();
  const binding = owner.entry?.bindings[hook.key];
  const written = hook.native?.files?.filter((f) => !f.missing);
  const named = (name: string) => (
    <span className="text-xs font-semibold text-ink-2">
      {t('hooks.board.read.script')}{' '}
      <code dir="ltr" className="font-mono font-normal">
        {name}
      </code>
    </span>
  );
  if (hook.native && written?.length)
    return written.map((f) => (
      <div key={f.path} className="flex flex-col gap-1.5">
        {named(shortenHome(f.path))}
        <ScriptFile row={hook.native!} path={f.path} />
      </div>
    ));
  if (hook.native) return null;
  const files = Object.entries(binding?.files ?? {}).map(([name, text]) => [name, text, name]);
  // Code is TypeScript whatever the file it lands in is called.
  if (binding?.code) files.unshift([hook.event, binding.code, 'hook.ts']);
  return files.map(([name, content, lang]) => (
    <div key={name} className="flex flex-col gap-1.5">
      {named(name)}
      <HookCode text={content} lang={lang} />
    </div>
  ));
}

/** Some hooks of one owner, read over the page. */
export default function HooksReadDialog({
  owner,
  hooks,
  accounts,
  on,
  onClose,
}: {
  owner: HookOwner;
  hooks: ModelHook[];
  accounts: Record<string, string>;
  on: OwnerHandlers;
  onClose: () => void;
}) {
  const t = useT();
  const first = hooks[0];
  const removable = removableIds({ ...owner, hooks });
  const canRemove = owner.mine ? Boolean(owner.entry) : removable.length > 0;
  return (
    <DialogShell open onClose={onClose} padding="none" maxWidth="3xl" ariaLabel={ownerTitle(owner)}>
      <DialogHeader
        className="sep"
        titleClassName="min-w-0"
        onClose={onClose}
        title={
          <span className="flex min-w-0 items-center gap-x-3 gap-y-1 max-sm:flex-wrap">
            <Mark owner={owner} />
            <span className="truncate sm:max-w-[55%] sm:shrink-0" title={ownerTitle(owner)}>
              {ownerTitle(owner)}
            </span>
            <span className="flex min-w-0 items-center gap-1.5 text-[13px] font-normal text-ink-2">
              <AgentIcon target={first.agent} size={14} />
              <span className="shrink-0">{keyLabel(accounts, first.key)}</span>
              <code
                dir="ltr"
                className="truncate font-mono text-xs text-ink-3 rtl:text-right"
                title={first.path}
              >
                {shortenHome(first.path)}
              </code>
            </span>
          </span>
        }
      />
      <div className="db">
        {uniq(hooks.map((h) => h.command)).map((command) => {
          const same = hooks.filter((h) => h.command === command);
          const lost = missingFiles(brokenHooks(same));
          return (
            <div key={command} className="flex flex-col gap-5">
              {lost.length > 0 && (
                <div className="ss-note bad">
                  <AlertCircle size={16} />
                  <span className="min-w-0 flex-1">
                    {t('hooks.board.read.missing')}
                    {lost.map((file) => (
                      <code
                        dir="ltr"
                        key={file}
                        className="block font-mono text-xs [overflow-wrap:anywhere] rtl:text-right"
                      >
                        {shortenHome(file)}
                      </code>
                    ))}
                  </span>
                </div>
              )}
              {command && (
                <>
                  <div className="flex flex-col gap-1.5">
                    <Label>{t('hooks.board.read.when')}</Label>
                    <span className="flex flex-wrap gap-x-4 gap-y-1.5">
                      {same.map((h) => (
                        <span key={h.id} className="flex items-center gap-1.5 text-[13px]">
                          {whenOf(t, h)}
                          <span className="ss-tag" title={matchWords(t, h.agent, h.matcher)}>
                            {h.event}
                            {h.matcher && ` · ${h.matcher}`}
                            {h.cond && ` · if ${h.cond}`}
                          </span>
                        </span>
                      ))}
                    </span>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <Label>{t('hooks.board.command')}</Label>
                    <CommandCode text={command} />
                  </div>
                </>
              )}
              {/* A code file has no command; each is shown under its own name. */}
              {(command ? same.slice(0, 1) : same).map((h) => (
                <Scripts key={h.id} owner={owner} hook={h} />
              ))}
            </div>
          );
        })}
      </div>
      {(canRemove || (owner.mine && owner.entry)) && (
        <div className="df !justify-start">
          {canRemove && (
            <Button
              variant="ghost"
              className="flush"
              onClick={() => {
                onClose();
                if (owner.mine) on.onRemove(owner);
                else on.onDrop(owner, removable);
              }}
            >
              <Trash2 size={14} />
              {owner.mine || removable.length < 2
                ? t('mcp.remove')
                : t(plural('hooks.board.removeThese', removable.length), {
                    count: removable.length,
                  })}
            </Button>
          )}
          <span className="flex-1" />
          {owner.mine && owner.entry && (
            <Button
              variant="secondary"
              onClick={() => {
                onClose();
                on.onEdit(owner);
              }}
            >
              <Pencil size={14} />
              {t('mcp.edit')}
            </Button>
          )}
        </div>
      )}
    </DialogShell>
  );
}
