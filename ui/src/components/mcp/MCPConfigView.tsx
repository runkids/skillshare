import { useState } from 'react';
import type { KeyboardEvent, ReactNode } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { mcpApi, type MCPMutation } from '../../api/mcp';
import { Folder, Lock, TriangleAlert } from 'lucide-react';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import CodeView from '../CodeView';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Spinner from '../Spinner';
import { useT, plural } from '../../i18n';
import { inside, targetLabel, toolGapKey } from './mcpView';
import { queryKeys } from '../../lib/queryKeys';
import { fileName, shortenHome } from '../../lib/paths';
import { useAppContext } from '../../context/AppContext';
import { useMcpQuery } from '../../hooks/useSharedQueries';

/** The list item for the Skillshare source; Agents use their target name. */
const SOURCE = '';

const formatOf = (path: string) =>
  ({ json: 'JSON', jsonc: 'JSONC', toml: 'TOML', yaml: 'YAML', yml: 'YAML' })[
    path.split('.').pop()?.toLowerCase() ?? ''
  ];

/** Says the view is read-only; a dialog puts it in its footer, beside its buttons. */
export function MCPConfigHint() {
  const t = useT();
  return (
    <span className="flex flex-1 items-center gap-1.5 text-xs text-ink-3">
      <Lock size={13} aria-hidden="true" className="shrink-0" />
      {t('mcp.viewConfigHint')}
    </span>
  );
}

/**
 * What Sync would write for one server, per Agent. Read only on purpose: the source keeps
 * secrets as references, and an editable native view would invite pasting them back in as plain text.
 */
export default function MCPConfigView({
  mutation,
  fill = false,
}: {
  mutation: MCPMutation;
  /**
   * Takes the height of its sized dialog body: the list and the file stretch to it and scroll
   * inside, and the dialog's footer carries MCPConfigHint.
   */
  fill?: boolean;
}) {
  const t = useT();
  const { isProjectMode, projectRoot } = useAppContext();
  const sourcePath = useMcpQuery().data?.source.path;
  const targets = mutation.server?.targets ?? [];
  const [picked, setPicked] = useState<string>();
  // Pi previews read native settings and ownership; keep the previous view while refreshing.
  const view = useQuery({
    queryKey: queryKeys.mcpRender(JSON.stringify(mutation)),
    queryFn: () => mcpApi.render(mutation),
    placeholderData: keepPreviousData,
  });
  const files = view.data?.rendered.filter((r) => r.content !== undefined && !r.error).length ?? 0;

  const root = mutation.project ?? (isProjectMode ? projectRoot : undefined);
  // A shared server has a file in each project that uses it, each with that project's targets
  // and overrides, so its list is every file rendered rather than one per target.
  const shared = mutation.server?.global === false && !root;
  const entries = shared
    ? (view.data?.rendered ?? []).map((r) => ({ key: r.path || r.target, target: r.target, r }))
    : targets.map((target) => ({
        key: target,
        target,
        r: view.data?.rendered.find((r) => r.target === target),
      }));
  const items = [SOURCE, ...entries.map((e) => e.key)];
  const shown =
    picked !== undefined && items.includes(picked) ? picked : (entries[0]?.key ?? SOURCE);
  const current = entries.find((e) => e.key === shown);
  // Paths in the list are relative to the scope: the project root, or home for the global config.
  // Claude Code's off list sits in ~/.claude.json even for a project, so it keeps its ~.
  const relative = (path: string) =>
    root
      ? inside(root, path)
        ? path.slice(root.length + 1)
        : shortenHome(path)
      : shortenHome(path).replace(/^~[\\/]/, '');
  const sourceHint = !sourcePath
    ? ''
    : mutation.project
      ? `${fileName(sourcePath)} · mcp.projects`
      : root && inside(root, sourcePath)
        ? relative(sourcePath)
        : fileName(sourcePath);
  const sourceJSON = JSON.stringify({ [mutation.name ?? 'server']: mutation.server }, null, 2);

  const move = (e: KeyboardEvent<HTMLDivElement>) => {
    const step = e.key === 'ArrowDown' ? 1 : e.key === 'ArrowUp' ? -1 : 0;
    if (!step) return;
    e.preventDefault();
    const next = Math.min(items.length - 1, Math.max(0, items.indexOf(shown) + step));
    setPicked(items[next]);
    e.currentTarget.querySelectorAll('button')[next]?.focus();
  };
  const item = (
    key: string,
    icon: ReactNode,
    label: string,
    hint: string,
    title?: string,
    error?: string,
  ) => (
    <button
      key={key}
      type="button"
      aria-pressed={shown === key}
      onClick={() => setPicked(key)}
      className={`ss-tn !h-auto min-h-[50px] w-full !gap-2.5 !px-2.5 py-1.5 text-left${shown === key ? ' sel' : ''}`}
    >
      <span
        className={`flex w-[18px] shrink-0 justify-center ${shown === key ? '' : 'text-ink-2'}`}
      >
        {icon}
      </span>
      <span className="flex min-w-0 flex-1 flex-col gap-px">
        <span className={`truncate text-[13px] ${shown === key ? 'font-bold' : 'font-semibold'}`}>
          {label}
        </span>
        {/* On the selection colour the hint keeps its ink; --ink-3 fades out on Playful's amber. */}
        {hint && (
          <span
            dir="ltr"
            className={`truncate font-mono text-[11px] rtl:text-right ${shown === key ? 'opacity-70' : 'text-ink-3'}`}
            title={title}
          >
            {hint}
          </span>
        )}
      </span>
      {error && (
        <span className="shrink-0 text-warn" title={error}>
          <TriangleAlert size={14} aria-hidden="true" />
          <span className="sr-only">{error}</span>
        </span>
      )}
    </button>
  );

  const rendered = current?.r;
  const path = shown === SOURCE ? sourcePath : rendered?.path;
  const content = shown === SOURCE ? sourceJSON : rendered?.content;
  const format = shown !== SOURCE && path ? formatOf(path) : undefined;
  return (
    <>
      <div className="flex flex-wrap items-center gap-2.5">
        {view.data && (
          <span className="text-sm font-semibold">
            {t(plural('mcp.viewConfigFiles', files), { count: files })}
          </span>
        )}
        <span
          className="inline-flex h-[26px] min-w-0 items-center gap-1.5 rounded-full border border-line bg-sunken px-2.5 text-xs text-ink-2"
          title={root}
        >
          <Folder size={13} aria-hidden="true" />
          <span className="truncate">
            {root ? (
              <>
                {t('app.project')} {fileName(root)} · <bdi dir="ltr">{shortenHome(root)}</bdi>
              </>
            ) : (
              t('app.global')
            )}
          </span>
        </span>
      </div>
      {view.error && (
        <div className="ss-note bad">
          <span className="flex-1">{(view.error as Error).message}</span>
        </div>
      )}
      <div className={`flex gap-4 ${fill ? 'min-h-0 flex-1 !shrink' : 'items-start'}`}>
        <div
          className={`mt-2 flex w-[212px] shrink-0 flex-col gap-0.5 overflow-y-auto ${fill ? '' : 'max-h-[420px]'}`}
          onKeyDown={move}
        >
          {item(
            SOURCE,
            <Folder size={16} aria-hidden="true" />,
            t('mcp.sourceConfig'),
            sourceHint,
            sourcePath,
          )}
          <div className="mx-2.5 my-1 border-t border-line-soft" role="separator" />
          {entries.map(({ key, target, r }) =>
            item(
              key,
              <AgentIcon target={target} size={18} />,
              targetLabel(target),
              r ? relative(r.path) : '',
              r?.path,
              r?.error,
            ),
          )}
        </div>
        <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-2.5">
          <div className="flex min-h-8 shrink-0 items-center gap-2.5">
            {shown === SOURCE ? (
              <Folder size={16} className="shrink-0 text-ink-2" aria-hidden="true" />
            ) : (
              <AgentIcon target={current?.target ?? shown} size={18} />
            )}
            <span
              dir={path ? 'ltr' : undefined}
              className="min-w-0 flex-1 truncate font-mono text-xs rtl:text-right"
              title={path}
            >
              {path
                ? shortenHome(path)
                : shown === SOURCE
                  ? t('mcp.sourceConfig')
                  : targetLabel(current?.target ?? shown)}
            </span>
            {format && <span className="ss-tag">{format}</span>}
            {content !== undefined && <CopyButton value={content} />}
          </div>
          {shown !== SOURCE && view.isPending && <Spinner size="sm" />}
          {rendered?.error && (
            <div className="ss-note warn">
              <span className="flex-1">{rendered.error}</span>
            </div>
          )}
          {rendered?.toolGaps?.length ? (
            <div className="ss-note warn">
              <span className="flex-1">
                {t('mcp.tools.notAppliedHere', {
                  parts: rendered.toolGaps
                    .map((gap) => t(toolGapKey(gap)))
                    .join(t('mcp.tools.partSeparator')),
                })}
              </span>
            </div>
          ) : null}
          {content !== undefined && (
            <CodeView
              content={content}
              lang={shown === SOURCE ? 'json' : (path ?? '')}
              className={fill ? 'min-h-0 flex-1' : 'max-h-[420px]'}
            />
          )}
        </div>
      </div>
      {!fill && <MCPConfigHint />}
    </>
  );
}

/** The same view for a server as it is saved, reached from its row. */
export function MCPConfigDialog({
  mutation,
  onClose,
}: {
  mutation: MCPMutation;
  onClose: () => void;
}) {
  const t = useT();
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      ariaLabel={t('mcp.viewConfig')}
      className="!max-w-[880px]"
    >
      <DialogHeader
        title={t('mcp.viewConfig')}
        subtitle={mutation.name}
        subtitleProps={{ className: 'truncate font-mono text-xs text-ink-3' }}
        onClose={onClose}
      />
      {/* The server dialog's height, so the file has the same room wherever the view opens. */}
      <div className="db h-[600px]">
        <MCPConfigView mutation={mutation} fill />
      </div>
      <div className="df">
        <MCPConfigHint />
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
      </div>
    </DialogShell>
  );
}
