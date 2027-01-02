import type { CSSProperties, ReactNode } from 'react';
import { Folder, FolderDot, Globe, ToggleRight } from 'lucide-react';
import AgentIcon from '../AgentIcon';
import AgentTile from '../AgentTile';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Wire from '../Wire';
import { useT, plural } from '../../i18n';
import { relativeTo, shortenHome } from '../../lib/paths';
import { lightLags, wire } from '../../lib/wires';
import { useTooltip } from '../../hooks/useTooltip';
import { baseName } from '../projects/projectView';
import { targetLabel } from './mcpView';
import type { projectReach, ServerReach } from './mcpView';

interface Props {
  root: string;
  /** The servers of each kind, with the Agents that load them here. */
  reach: ReturnType<typeof projectReach>;
  /** The Agents with a file in this project. */
  files: string[];
  paths: Record<string, string>;
  /** Where an Agent loads global servers from. */
  globalPaths: Record<string, string>;
  /** Other accounts of an Agent, which read its files in the project. */
  accounts?: Record<string, { agent: string }>;
  onClose: () => void;
}

// One fixed drawing, scrolled sideways on a narrow screen rather than squeezed.
const W = 1148;
const SOURCE = { x: 24, w: 262, h: 62 };
const PROJECT = { x: 452, w: 220, h: 154 };
const FILES = { x: 838, w: 286 };
const CARD = { h: 54, step: 64 };
// Past this many files they share one list.
const MAX_CARDS = 5;
const ROW = 32;
const MAX_ROWS = 11;
// A tip has one column of names, then two, then says how many more there are, so it stays short
// enough to fit beside its box.
const TIP_ROWS = 8;
// The most Agents a tip has a column for.
const TIP_AGENTS = 8;

/** A long name on one line: the start and the end are what tell names apart. */
const cut = (name: string, most: number) =>
  name.length > most ? `${name.slice(0, most - 13)}…${name.slice(-12)}` : name;

const loads = (server: ServerReach) => server.targets.length > 0;

const place = (x: number, y: number, w: number, h: number, at: number) =>
  ({ left: x, top: y - h / 2, width: w, height: h, '--at': `${at}s` }) as CSSProperties;

function Caption({ x, y, children }: { x: number; y: number; children: ReactNode }) {
  return (
    <span
      className="absolute text-xs font-medium leading-[18px] text-ink-3"
      style={{ left: x + 2, top: y }}
    >
      {children}
    </span>
  );
}

/** A box whose tip names its servers, those no Agent loads last. */
function ServersBox({
  title,
  servers,
  logos,
  paths = [],
  className = 'ss-node',
  style,
  children,
}: {
  title: string;
  servers: ServerReach[];
  /** Shows which Agents load each server. */
  logos?: boolean;
  /** The files they load from, which the box may cut short. */
  paths?: string[];
  className?: string;
  style: CSSProperties;
  children: ReactNode;
}) {
  const t = useT();
  const any = servers.length > 0;
  const rows = [...servers.filter(loads), ...servers.filter((s) => !loads(s))];
  const two = rows.length > TIP_ROWS;
  const more = rows.length - TIP_ROWS * 2;
  // Each Agent keeps its place in every row, so a row that lacks one shows it.
  const agents = logos ? [...new Set(rows.flatMap(({ targets }) => targets))].sort() : [];
  const columns = agents.slice(0, TIP_AGENTS);
  const { handlers, tip } = useTooltip({
    card: true,
    content: any && (
      <span
        className="flex flex-col gap-1"
        // As wide as its box, less the card's own padding and border.
        style={{ minWidth: Number(style.width ?? FILES.w) - 26 }}
      >
        {paths.length > 0 && (
          <span className="mb-1 pb-1.5 font-mono text-[11px] text-ink-3 [border-bottom:var(--sep)] [overflow-wrap:anywhere]">
            {paths.map((path) => (
              <span dir="ltr" key={path} className="block rtl:text-right">
                {path}
              </span>
            ))}
          </span>
        )}
        <span
          className={`grid gap-x-8 gap-y-0.5 ${two ? 'grid-flow-col grid-cols-2' : ''}`}
          style={two ? { gridTemplateRows: `repeat(${TIP_ROWS}, auto)` } : undefined}
        >
          {rows.slice(0, TIP_ROWS * 2).map((server) => {
            const rest = server.targets.filter((x) => agents.indexOf(x) >= TIP_AGENTS).length;
            return (
              <span key={server.name} className="flex min-h-6 items-center justify-between gap-6">
                <span
                  className={`whitespace-nowrap font-mono ${loads(server) ? '' : 'text-ink-3'}`}
                >
                  {cut(server.name, two ? 28 : 40)}
                </span>
                {!loads(server) ? (
                  <span className="shrink-0 text-ink-3">{t('mcp.projects.offBadge')}</span>
                ) : (
                  logos && (
                    <span className="flex shrink-0 items-center gap-1.5">
                      {columns.map((agent) => (
                        <span key={agent} className="grid size-4 place-items-center">
                          {server.targets.includes(agent) ? (
                            <AgentIcon target={agent} size={15} />
                          ) : (
                            <span className="size-[3px] rounded-full bg-line-2" />
                          )}
                        </span>
                      ))}
                      {agents.length > TIP_AGENTS && (
                        <span className="w-5 text-right text-[11px] text-ink-3">
                          {rest > 0 && `+${rest}`}
                        </span>
                      )}
                    </span>
                  )
                )}
              </span>
            );
          })}
        </span>
        {more > 0 && <span className="text-ink-3">+{more}</span>}
      </span>
    ),
  });
  const said = rows.map((server) => {
    if (!loads(server)) return `${server.name} (${t('mcp.projects.offBadge')})`;
    if (!logos) return server.name;
    const targets = server.targets.map(targetLabel).join(', ');
    return `${server.name} (${t('mcp.projects.onIn', { targets })})`;
  });
  return (
    <>
      <div
        className={`${className} ${any ? 'tip' : ''}`}
        style={style}
        role="group"
        aria-label={any ? `${title}: ${said.join(', ')}` : title}
        tabIndex={any ? 0 : undefined}
        {...handlers}
      >
        {children}
      </div>
      {tip}
    </>
  );
}

/** How the three kinds of server reach this project, and which of them each Agent loads. */
export default function MCPFlowDialog({
  root,
  reach,
  files: written,
  paths,
  globalPaths,
  accounts = {},
  onClose,
}: Props) {
  const t = useT();
  const loaded = [...reach.global, ...reach.shared, ...reach.own].filter(loads);
  // A name can be both global and the project's own, for different Agents: one server here.
  const merged = [...new Set(loaded.map(({ name }) => name))].map((name) => ({
    name,
    targets: loaded.filter((server) => server.name === name).flatMap(({ targets }) => targets),
  }));
  const total = merged.length;
  const files = [...new Set([...written, ...loaded.flatMap(({ targets }) => targets)])].sort();
  const serversOf = (file: string) => loaded.filter(({ targets }) => targets.includes(file));
  const counts = (servers: ServerReach[]) => ({
    on: servers.filter(loads).length,
    total: servers.length,
  });
  // An Agent loads global servers from its own file, and all others from the project's.
  const pathsOf = (file: string) => {
    const has = (servers: ServerReach[]) => servers.some(({ targets }) => targets.includes(file));
    const inProject = paths[accounts[file]?.agent ?? file];
    const found = [
      has([...reach.shared, ...reach.own]) && inProject,
      has(reach.global) && globalPaths[file],
    ].filter((path) => !!path);
    return (found.length > 0 ? found : [inProject]).map((path) => relativeTo(root, path || ''));
  };
  const countOf = (servers: ServerReach[]) =>
    t(plural('mcp.flow.count', servers.length), { count: servers.length });
  const cards = files.length <= MAX_CARDS;
  const filesHeight = cards
    ? files.length * CARD.step - (CARD.step - CARD.h)
    : Math.min(files.length, MAX_ROWS) * ROW + 16;
  const height = Math.max(420, filesHeight + 140);
  const middle = height / 2;
  const filesTop = middle - filesHeight / 2;
  const sources = [
    {
      key: 'global',
      icon: <Globe size={17} />,
      title: t('mcp.projects.globalServers'),
      line: t('mcp.flow.global', counts(reach.global)),
      servers: reach.global,
      y: middle - 76,
    },
    {
      key: 'shared',
      icon: <ToggleRight size={17} />,
      title: t('mcp.projects.shared'),
      line: t('mcp.flow.shared', counts(reach.shared)),
      servers: reach.shared,
      y: middle,
    },
    {
      key: 'own',
      icon: <FolderDot size={17} />,
      title: t('mcp.projects.onlyHere'),
      line: t('mcp.flow.own', { count: reach.own.length }),
      servers: reach.own,
      y: middle + 90,
    },
  ];
  const cardY = (i: number) => filesTop + i * CARD.step + CARD.h / 2;
  const sourceEnd = SOURCE.x + SOURCE.w;
  const projectEnd = PROJECT.x + PROJECT.w;
  // Nothing on a side, no line: only what carries MCPs is connected.
  const inward = sources
    .filter(({ servers }) => servers.some(loads))
    .map(({ key, y }) => ({
      from: key,
      to: 'project',
      d: wire(sourceEnd, y, PROJECT.x, middle),
      x0: sourceEnd,
      x1: PROJECT.x,
      at: 0.12,
    }));
  const outward = (cards ? files.filter((file) => serversOf(file).length > 0) : ['files'])
    .slice(0, total > 0 ? undefined : 0)
    .map((file) => ({
      from: 'project',
      to: file,
      d: wire(projectEnd, middle, FILES.x, cards ? cardY(files.indexOf(file)) : middle),
      x0: projectEnd,
      x1: FILES.x,
      at: 0.4,
    }));
  const inLags = lightLags(inward);
  const outLags = lightLags(outward);
  const title = t('mcp.flow.title');
  const name = baseName(root);
  return (
    <DialogShell open onClose={onClose} maxWidth="6xl" padding="none" ariaLabel={title}>
      <DialogHeader title={title} onClose={onClose} className="sep" />
      <div className="ss-rel mcp ss-stage min-h-0 overflow-auto">
        <div className="relative mx-auto" style={{ width: W, height }}>
          <Caption x={SOURCE.x} y={middle - 133}>
            {t('mcp.flow.defined')}
          </Caption>
          <Caption x={FILES.x} y={filesTop - 26}>
            {t('mcp.flow.files')} · {files.length}
          </Caption>
          {[...inward, ...outward].map((line, i) => (
            <Wire
              key={`${line.from}>${line.to}`}
              {...line}
              width={W}
              tone="ok"
              light="on"
              lightAt={0.9}
              lag={i < inward.length ? inLags[i] : outLags[i - inward.length]}
            />
          ))}
          {sources.map((source, i) => (
            <ServersBox
              key={source.key}
              title={source.title}
              servers={source.servers}
              logos
              className={`ss-node ${source.servers.some(loads) ? '' : 'off'}`}
              style={place(SOURCE.x, source.y, SOURCE.w, SOURCE.h, i * 0.04)}
            >
              <span className={`ss-node-i ${source.servers.some(loads) ? '' : 'plain'}`}>
                {source.icon}
              </span>
              <span className="min-w-0">
                <b
                  className={`block truncate text-[13px] ${source.servers.some(loads) ? '' : 'text-ink-2'}`}
                >
                  {source.title}
                </b>
                <span className="block truncate text-xs text-ink-3">{source.line}</span>
              </span>
            </ServersBox>
          ))}
          <ServersBox
            title={name}
            servers={merged}
            logos
            className={`ss-node flex-col justify-center !gap-1 text-center ${total > 0 ? 'main' : ''}`}
            style={place(PROJECT.x, middle, PROJECT.w, PROJECT.h, 0.2)}
          >
            <span className={`ss-node-i big ${total > 0 ? '' : 'plain'}`}>
              <Folder size={24} />
            </span>
            <b
              className="mt-1.5 max-w-full truncate font-mono text-[15px]"
              title={shortenHome(root)}
            >
              {name}
            </b>
            <span className="text-[12.5px] text-ink-2">
              {total > 0
                ? t(plural('mcp.flow.loads', total), { count: total })
                : t('mcp.flow.loads.none')}
            </span>
          </ServersBox>
          {cards ? (
            files.map((file, i) => {
              const servers = serversOf(file);
              return (
                <ServersBox
                  key={file}
                  title={targetLabel(file)}
                  servers={servers}
                  paths={pathsOf(file)}
                  className={`ss-node ${servers.length > 0 ? '' : 'off'}`}
                  style={place(FILES.x, cardY(i), FILES.w, CARD.h, 0.5 + i * 0.03)}
                >
                  <AgentTile target={file} />
                  <span className="min-w-0 flex-1">
                    <b className="block truncate text-[13px]">{targetLabel(file)}</b>
                    <span
                      dir="ltr"
                      className="block truncate font-mono text-[11.5px] text-ink-3 rtl:text-right"
                    >
                      {pathsOf(file)[0]}
                    </span>
                  </span>
                  <span className="shrink-0 text-xs text-ink-2">{countOf(servers)}</span>
                </ServersBox>
              );
            })
          ) : (
            <div
              className={`ss-node !block !p-0 ${total > 0 ? '' : 'back'}`}
              style={place(FILES.x, middle, FILES.w, filesHeight, 0.5)}
            >
              <div
                className="h-full overflow-y-auto p-1.5"
                tabIndex={0}
                role="group"
                aria-label={t('mcp.flow.files')}
              >
                {files.map((file) => {
                  const servers = serversOf(file);
                  return (
                    <ServersBox
                      key={file}
                      title={targetLabel(file)}
                      servers={servers}
                      paths={pathsOf(file)}
                      className={`flex items-center gap-2.5 rounded-[var(--r-in)] px-1.5 hover:bg-sunken ${servers.length > 0 ? '' : 'text-ink-3'}`}
                      style={{ height: ROW }}
                    >
                      <AgentIcon target={file} size={15} />
                      <span className="whitespace-nowrap text-[13px]">{targetLabel(file)}</span>
                      <span
                        dir="ltr"
                        className="min-w-0 flex-1 truncate text-right font-mono text-[11px] text-ink-3"
                      >
                        {pathsOf(file)[0]}
                      </span>
                      <span className="shrink-0 text-xs text-ink-2">{countOf(servers)}</span>
                    </ServersBox>
                  );
                })}
              </div>
            </div>
          )}
        </div>
      </div>
      <p className="px-[22px] py-3 text-[13px] text-ink-2 [border-top:var(--sep)]">
        {t('mcp.flow.caption')}
      </p>
    </DialogShell>
  );
}
