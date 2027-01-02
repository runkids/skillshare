import { useState } from 'react';
import { ChevronRight, Search } from 'lucide-react';
import type { DSHGroup, DSHServer } from '../../api/mcp';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { DSH_SEARCH_FROM, dshProblemKey, findDSH } from './dshView';

const DSH = 'DeepSeek Harness';
const tile = (
  <AgentTile target="deepseek-harness" iconSize={13} className="!h-[22px] !w-[22px] !rounded-md" />
);

/** Opens what DeepSeek Harness's own files say about MCP. Skillshare only reads them, so it is not a target here. */
export default function DSHServers({ groups }: { groups: DSHGroup[] }) {
  const t = useT();
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
        className="group flex min-h-8 w-full items-center gap-2.5 py-1 text-left"
      >
        {tile}
        <span className="min-w-0 flex-1 truncate text-[13.5px] font-medium">{DSH}</span>
        <span className="flex shrink-0 items-center gap-1 text-[12.5px] text-ink-3 group-hover:text-ink">
          {t('mcp.dsh.view')}
          <ChevronRight size={14} aria-hidden="true" />
        </span>
      </button>
      {open && <DSHDialog groups={groups} onClose={() => setOpen(false)} />}
    </>
  );
}

function DSHDialog({ groups, onClose }: { groups: DSHGroup[]; onClose: () => void }) {
  const t = useT();
  const [query, setQuery] = useState('');
  const many = groups.reduce((n, group) => n + group.servers.length, 0) >= DSH_SEARCH_FROM;
  const shown = findDSH(groups, query);
  const title = t('mcp.dsh.title');
  return (
    <DialogShell
      open
      onClose={onClose}
      maxWidth="xl"
      padding="none"
      ariaLabel={title}
      // A long list keeps its height, so searching does not move the field.
      className={many ? 'h-[640px]' : '!max-h-[min(640px,calc(100vh-2rem))]'}
    >
      <DialogHeader
        title={
          <span className="flex items-center gap-2.5">
            {tile}
            {title}
          </span>
        }
        className="!pb-3"
        onClose={onClose}
      />
      {many && (
        <div className="px-[22px] pb-3.5">
          <label className="ss-inp h-[34px] w-full">
            <Search size={14} className="shrink-0 text-ink-3" />
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t('mcp.dsh.find')}
              aria-label={t('mcp.dsh.find')}
            />
          </label>
        </div>
      )}
      <div className="relative flex min-h-0 flex-1 flex-col">
        <div
          role="region"
          aria-label={title}
          // Nothing inside takes the focus, so the list itself does, to scroll by keyboard.
          tabIndex={0}
          className="peer min-h-0 flex-1 overflow-y-auto [border-top:var(--sep)] focus-visible:!outline-none"
        >
          {shown.map((group) => (
            <section key={group.path}>
              <h3 className="ss-gh sticky top-0 z-[1] !min-h-[34px] !gap-1.5 !border-t-0 !px-[22px]">
                <span className="truncate font-semibold">
                  {group.profile ?? t('mcp.dsh.shared')}
                </span>
                {/* DSH's own word, so it stays English. */}
                {group.profile && <span className="font-normal text-ink-3">profile</span>}
              </h3>
              {group.problem && (
                <div className="px-[22px] py-2.5">
                  <span className="ss-st warn wrap">{t(dshProblemKey(group))}</span>
                  <span
                    dir="ltr"
                    className="block break-all pl-3.5 font-mono text-xs text-ink-3 rtl:text-right"
                  >
                    {shortenHome(group.path)}
                  </span>
                </div>
              )}
              {group.servers.map((server) => (
                <ServerRow key={server.name} server={server} />
              ))}
            </section>
          ))}
          {shown.length === 0 && (
            <p className="px-[22px] py-14 text-center text-[13px] text-ink-2">
              {t('mcp.dsh.none')}
            </p>
          )}
        </div>
        {/* The list's focus ring, over the headings that stick inside it. */}
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 z-[2] -outline-offset-2 outline-link peer-focus-visible:outline-2"
        />
      </div>
      <p className="px-[22px] py-3 text-[12.5px] text-ink-3 [border-top:var(--sep)]">
        {t('mcp.dsh.partial')}
      </p>
    </DialogShell>
  );
}

const TRANSPORT = { stdio: 'stdio', http: 'HTTP' };

function ServerRow({ server }: { server: DSHServer }) {
  const t = useT();
  const off = server.state === 'off' || server.state === 'shared-off';
  return (
    <div className="ss-r !min-h-11 !gap-4 !px-[22px]">
      <span
        className={`min-w-[40%] flex-1 font-mono text-[13.5px] font-semibold [overflow-wrap:anywhere] ${off ? 'text-ink-3' : ''}`}
      >
        {server.name}
      </span>
      {server.state && (
        <span className={`ss-st wrap ${off ? 'off' : 'warn'}`}>
          {t(`mcp.dsh.state.${server.state}`)}
        </span>
      )}
      <span className="w-9 shrink-0 text-right text-[12.5px] text-ink-3">
        {server.transport && TRANSPORT[server.transport]}
      </span>
    </div>
  );
}
