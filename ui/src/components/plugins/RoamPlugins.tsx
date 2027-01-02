import { type ReactNode, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { roamKey } from './useRoamChecks';
import { isRoamNotRunning, pluginErrorMessage } from './pluginError';
import { quoteArg, roamSourceLabel } from './roamCommand';
import { pluginsApi } from '../../api/plugins';
import { useT } from '../../i18n';
import { ChevronRight, RefreshCw, LockKeyhole, Power, Search, Terminal } from 'lucide-react';
import Reveal from '../Reveal';
import Skeleton from '../Skeleton';
import Button from '../Button';
import Badge from '../Badge';
import CopyButton from '../CopyButton';
import IconButton from '../IconButton';
import { Input } from '../Input';
import AgentTile from '../AgentTile';
import DialogHeader from '../DialogHeader';
import ConfirmDialog from '../ConfirmDialog';
import DialogShell from '../DialogShell';
import EmptyState from '../EmptyState';

export function RoamDisclosure({
  summary,
  children,
  defaultOpen = false,
  className = '',
  buttonClass,
}: {
  summary: ReactNode;
  children: ReactNode;
  defaultOpen?: boolean;
  className?: string;
  buttonClass: string;
}) {
  const [open, setOpen] = useState(defaultOpen);
  return (
    <div className={className}>
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        className={`flex w-full items-center gap-2 text-left ${buttonClass}`}
      >
        <ChevronRight
          size={14}
          aria-hidden="true"
          className={`shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
        />
        {summary}
      </button>
      <Reveal still open={open}>
        {open && children}
      </Reveal>
    </div>
  );
}

export default function RoamPlugins({
  dialog,
}: {
  dialog?: { open: boolean; source?: string; failed?: boolean; setOpen: (v: boolean) => void };
} = {}) {
  const t = useT();
  const [localOpen, setLocalOpen] = useState(false);
  const { open, setOpen } = dialog ?? { open: localOpen, setOpen: setLocalOpen };
  const [adopt, setAdopt] = useState<{ source: string; count: number; revision: string }>();
  const [changing, setChanging] = useState(false);
  const [failure, setFailure] = useState('');
  const {
    data: latest,
    error,
    isFetching,
    refetch,
  } = useQuery({
    queryKey: roamKey,
    queryFn: () => pluginsApi.roam(),
    enabled: open,
    retry: false,
    refetchOnWindowFocus: false,
  });
  const stopped = isRoamNotRunning(error);
  // What a stopped Pi Roam last reported cannot be changed from here.
  const data = stopped ? undefined : latest;
  const [search, setSearch] = useState<string>();
  const [commandsOpen, setCommandsOpen] = useState(false);
  const body = useRef<HTMLDivElement>(null);
  const change = async (action: 'update' | 'import', source: string) => {
    if (!data?.revision || changing) return;
    setChanging(true);
    setFailure('');
    try {
      await pluginsApi.roamChange(action, source, data.revision);
    } catch (e) {
      // The refetch below shows a stopped Pi Roam.
      if (!isRoamNotRunning(e)) setFailure(pluginErrorMessage(e, t));
    } finally {
      await refetch();
      setChanging(false);
    }
  };
  const close = () => {
    if (changing) return;
    setFailure('');
    setAdopt(undefined);
    setCommandsOpen(false);
    setOpen(false);
    setSearch(undefined);
  };
  const query = (search ?? dialog?.source ?? '').trim().toLowerCase();
  const focused = search === undefined && dialog?.source;
  const matches = (name: string) =>
    focused ? name === focused : name.toLowerCase().includes(query);
  const names = new Set(data?.sources.flatMap((s) => s.plugins));
  const other = [...new Set(data?.plugins.map((p) => p.name))].filter(
    (name) => !names.has(name) && matches(name),
  );
  const sources =
    data?.sources.filter((s) => matches(s.source) || (!focused && s.plugins.some(matches))) ?? [];
  const command = (value: string) => (
    <div className="flex items-center gap-2 rounded-[var(--r-ctl)] bg-sunken px-3 py-2">
      <code dir="ltr" className="min-w-0 flex-1 text-xs [overflow-wrap:anywhere]">
        {value}
      </code>
      <CopyButton title={t('common.copy')} value={value} />
    </div>
  );
  const row = (name: string) => {
    const plugins = data?.plugins.filter((p) => p.name === name);
    if (!plugins?.length)
      return (
        <li key={name} className="flex justify-between gap-2 py-2 text-xs">
          <code className="break-all">{name}</code>
          <Badge>{t('plugins.roamUnavailable')}</Badge>
        </li>
      );
    return plugins.map((p, i) => {
      const locked = p.switch?.kind === 'locked';
      const required = p.switch?.kind === 'required';
      const loaded = p.state === 'loaded';
      const state = loaded
        ? t('plugins.roamLoaded')
        : p.state === 'off'
          ? t('mcp.nav.piOff')
          : p.state;
      return (
        <li key={`${p.name}:${i}`}>
          <RoamDisclosure
            buttonClass="py-2"
            summary={
              <>
                <span className="min-w-0 flex-1 break-all text-[13px] font-medium">{name}</span>
                {locked && (
                  <span title={t('plugins.roamLocked')}>
                    <LockKeyhole
                      size={13}
                      aria-label={t('plugins.roamLocked')}
                      className="text-ink-3"
                    />
                  </span>
                )}
                {required && loaded ? (
                  <Badge>{t('plugins.roamRequired')}</Badge>
                ) : (
                  <Badge variant={loaded ? 'success' : 'default'} dot>
                    {state}
                  </Badge>
                )}
              </>
            }
          >
            <div className="flex flex-wrap gap-x-4 gap-y-1 pb-3 pl-5 text-xs text-ink-2">
              <span>
                {t('resources.col.source')} · {p.origin}
              </span>
              <span>
                {t('resources.col.status')} · {state}
              </span>
              <span>
                {[
                  locked ? t('plugins.roamLocked') : required ? t('plugins.roamRequired') : null,
                  locked || p.switch?.kind === 'free'
                    ? p.switch?.on
                      ? t('mcp.nav.piOn')
                      : t('mcp.nav.piOff')
                    : required
                      ? null
                      : (p.switch?.kind ?? t('plugins.roamUnavailable')),
                  p.switch?.by?.kind,
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
            </div>
          </RoamDisclosure>
        </li>
      );
    });
  };
  return (
    <>
      <button
        type="button"
        className="group flex min-h-8 w-full items-center gap-2.5 py-1 text-left"
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
      >
        <AgentTile target="pi-roam" iconSize={16} className="!h-[22px] !w-[22px] !rounded-md" />
        <span className="flex-1 text-[13.5px] font-medium">Pi Roam</span>
        <span className="text-xs text-ink-3">
          {stopped
            ? t('plugins.roamStopped')
            : dialog?.failed
              ? t('plugins.unverified')
              : 'default'}
        </span>
        <ChevronRight size={14} className="text-ink-3" aria-hidden="true" />
      </button>
      <DialogShell
        open={open}
        onClose={close}
        maxWidth="xl"
        padding="none"
        ariaLabel="Pi Roam"
        className="h-[min(560px,calc(100dvh-2rem))]"
      >
        <DialogHeader
          className="!justify-start [&>div:first-child]:flex-1 !gap-2"
          title={
            <span className="flex items-center gap-2">
              <AgentTile target="pi-roam" />
              Pi Roam
            </span>
          }
          subtitle={data ? `default · v${data.version}` : 'default'}
          onClose={close}
        >
          <IconButton
            label={t('plugins.roamTerminal')}
            aria-expanded={commandsOpen}
            className={commandsOpen ? 'bg-sunken text-ink' : ''}
            icon={<Terminal size={16} />}
            onClick={() => {
              if (!commandsOpen && body.current) body.current.scrollTop = 0;
              setCommandsOpen(!commandsOpen);
            }}
          />
          <IconButton
            label={t('plugins.refresh')}
            disabled={isFetching}
            onClick={() => void refetch()}
            icon={<RefreshCw size={15} className={isFetching ? 'animate-spin' : ''} />}
          />
        </DialogHeader>
        {dialog?.failed && !stopped && (
          <p role="alert" className="mx-[22px] mt-3 text-sm text-danger">
            {t('plugins.unverified')}
          </p>
        )}
        {failure && (
          <p role="alert" className="mx-[22px] mt-3 text-sm text-danger">
            {failure}
          </p>
        )}
        {data && (
          <div className="mx-[22px] mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-[13px] text-ink-2">
            <span>
              {t('plugins.title')} <strong className="text-ink">{data.plugins.length}</strong>
            </span>
            <span>
              {t('plugins.roamSources')} <strong className="text-ink">{data.sources.length}</strong>
            </span>
            {data.plugins.some((p) => p.switch?.kind === 'locked') && (
              <Badge>
                {t('plugins.roamLocked')} ·{' '}
                {data.plugins.filter((p) => p.switch?.kind === 'locked').length}
              </Badge>
            )}
          </div>
        )}
        {data && (dialog?.source || data.plugins.length > 12 || data.sources.length > 5) && (
          <div className="relative mx-[22px] mt-3">
            <Search
              size={15}
              aria-hidden="true"
              className="absolute left-3 top-1/2 -translate-y-1/2 text-ink-3"
            />
            <Input
              type="search"
              className="!pl-9"
              value={search ?? dialog?.source ?? ''}
              aria-label={t('plugins.roamSearch')}
              placeholder={t('plugins.roamSearch')}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>
        )}
        <div
          ref={body}
          className="db mt-2 min-w-0 flex-1 text-sm [mask-image:linear-gradient(transparent,black_14px,black_calc(100%_-_18px),transparent)]"
          key={query}
          aria-busy={isFetching}
        >
          <Reveal open={commandsOpen} still className="!grow-0">
            {commandsOpen && (
              <section className="space-y-2 text-[13px]">
                <h3 className="font-semibold">{t('plugins.roamTerminal')}</h3>
                <p className="text-ink-2">{t('plugins.roamHint')}</p>
                {command('skillshare plugin add <source> --target pi-roam -g')}
                {command('skillshare plugin check --target pi-roam -g')}
              </section>
            )}
          </Reveal>
          {stopped && (
            <div role="status">
              <EmptyState
                icon={Power}
                description={t('plugins.roamNotRunning')}
                action={
                  <Button variant="secondary" disabled={isFetching} onClick={() => void refetch()}>
                    {t('syncPreview.retryButton')}
                  </Button>
                }
              />
            </div>
          )}
          {error && !stopped && (
            <div
              role="alert"
              className="flex flex-wrap items-center justify-between gap-2 break-all text-danger"
            >
              {error.message}
              <Button variant="ghost" disabled={isFetching} onClick={() => void refetch()}>
                {t('syncPreview.retryButton')}
              </Button>
            </div>
          )}
          {!data && !error && (
            <>
              <Skeleton />
              <Skeleton />
              <Skeleton />
            </>
          )}
          {data && (
            <>
              {!sources.length && !other.length && (
                <p className="text-ink-2">
                  {query ? t('resources.noMatches.title') : t('plugins.roamEmpty')}
                </p>
              )}
              {(!!sources.length || !!other.length) && (
                <div className="divide-y divide-line rounded-[var(--r-box)] border border-line">
                  {sources.map((s) => {
                    const label = roamSourceLabel(s.source);
                    const available = s.update?.result.kind === 'available';
                    const plans = data.plans.filter(
                      (plan) => plan.source === s.source && (plan.action !== 'update' || available),
                    );
                    const to = s.update?.result.to;
                    return (
                      <RoamDisclosure
                        key={s.source}
                        defaultOpen={Boolean(
                          query ||
                          available ||
                          s.changes?.length ||
                          s.state.kind !== 'ready' ||
                          s.plugins.some((n) => !data.plugins.some((p) => p.name === n)),
                        )}
                        buttonClass="px-3 py-2"
                        summary={
                          <>
                            <span title={s.source} className="min-w-0 flex-1">
                              <span className="block truncate text-[13px] font-medium">
                                {label.name}
                              </span>
                              <span className="block truncate text-xs text-ink-3">
                                {label.detail}
                              </span>
                            </span>
                            {available && (
                              <Badge variant="warning">{t('resourceDetail.actions.update')}</Badge>
                            )}
                            <Badge variant={s.managed ? 'success' : 'default'}>
                              {s.managed ? t('plugins.roamManaged') : t('plugins.roamUnmanaged')}
                            </Badge>
                            <span className="text-xs text-ink-3">{s.plugins.length}</span>
                          </>
                        }
                      >
                        <div className="space-y-2 pb-3 pl-8 pr-3">
                          <code
                            dir="ltr"
                            className="block break-all text-xs text-ink-2 rtl:text-right"
                          >
                            {s.source}
                          </code>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-ink-2">
                            <Badge variant={s.state.kind === 'ready' ? 'success' : 'warning'}>
                              {s.state.kind === 'ready' ? t('plugins.roamReady') : s.state.kind}
                            </Badge>
                            <span>{s.listing.layer}</span>
                            {!!s.listing.shadows?.length && <Badge>{t('mcp.override.tag')}</Badge>}
                            <span>{s.running?.version}</span>
                            <code title={s.running?.commit}>{s.running?.commit?.slice(0, 7)}</code>
                            {to && <span>→ {to.version ?? to.commit?.slice(0, 7)}</span>}
                            {s.update &&
                              !available &&
                              (!dialog?.failed || s.update.result.kind !== 'current') && (
                                <Badge>
                                  {s.update.result.kind === 'current'
                                    ? t('plugins.allCurrent')
                                    : s.update.result.kind === 'failed'
                                      ? t('plugins.unverified')
                                      : s.update.result.kind}
                                </Badge>
                              )}
                          </div>
                          {!!s.changes?.length && (
                            <ul className="list-inside list-disc break-words text-xs">
                              {s.changes.map((change) => (
                                <li key={change}>{change}</li>
                              ))}
                            </ul>
                          )}
                          <ul className="divide-y divide-line">{s.plugins.map(row)}</ul>
                          {plans.map((plan) =>
                            plan.action === 'import' || plan.action === 'update' ? (
                              <div
                                key={plan.action}
                                className="flex justify-end border-t border-line pt-3"
                              >
                                <Button
                                  disabled={changing || isFetching || !data.revision}
                                  onClick={() => {
                                    if (plan.action === 'import' && data.revision) {
                                      setAdopt({
                                        source: s.source,
                                        count: plan.affected.length,
                                        revision: data.revision,
                                      });
                                    } else if (plan.action === 'update') {
                                      void change('update', s.source);
                                    }
                                  }}
                                >
                                  {plan.action === 'import'
                                    ? t('plugins.roamManage')
                                    : t('resourceDetail.actions.update')}
                                </Button>
                              </div>
                            ) : (
                              <RoamDisclosure
                                key={plan.action + plan.argument}
                                className="border-t border-line pt-2"
                                buttonClass="text-[13px]"
                                summary={
                                  <>
                                    <span
                                      className={
                                        plan.action === 'remove' ? 'text-danger' : 'text-ink'
                                      }
                                    >
                                      {plan.action === 'remove'
                                        ? t('mcp.remove')
                                        : plan.action === 'enable'
                                          ? t('resourceDetail.actions.enable')
                                          : plan.action === 'disable'
                                            ? t('resourceDetail.actions.disable')
                                            : plan.action}
                                    </span>
                                    <Badge>{plan.affected.length}</Badge>
                                  </>
                                }
                              >
                                <div className="mt-2 space-y-2 text-xs">
                                  <p className="break-words">{plan.affected.join(', ')}</p>
                                  {plan.action === 'remove' && (
                                    <p className="text-ink-2">{t('plugins.roamHint')}</p>
                                  )}
                                  {command(
                                    `skillshare plugin ${plan.action} ${quoteArg(plan.argument)} --target pi-roam -g`,
                                  )}
                                </div>
                              </RoamDisclosure>
                            ),
                          )}
                        </div>
                      </RoamDisclosure>
                    );
                  })}
                  {!!other.length && (
                    <RoamDisclosure
                      defaultOpen={!!query}
                      buttonClass="px-3 py-2.5"
                      summary={
                        <>
                          <span className="min-w-0 flex-1 truncate text-[13px] font-medium">
                            {t('plugins.roamOther')}
                          </span>
                          <span className="text-xs text-ink-3">{other.length}</span>
                        </>
                      }
                    >
                      <ul className="divide-y divide-line pb-1 pl-8 pr-3">{other.map(row)}</ul>
                    </RoamDisclosure>
                  )}
                </div>
              )}
            </>
          )}
        </div>
      </DialogShell>
      {adopt && (
        <ConfirmDialog
          open
          title={t('plugins.roamManage')}
          message={
            <div className="space-y-2">
              <p dir="ltr" className="break-all font-medium text-ink rtl:text-right">
                {adopt.source}
              </p>
              <p>{t('plugins.roamManageHelp', { count: adopt.count })}</p>
            </div>
          }
          onCancel={() => setAdopt(undefined)}
          disabled={isFetching || changing || data?.revision !== adopt.revision}
          onConfirm={() => {
            if (data?.revision !== adopt.revision) return;
            setAdopt(undefined);
            void change('import', adopt.source);
          }}
        />
      )}
    </>
  );
}
