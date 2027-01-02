import { copyText } from '../lib/copyText';
import { stoppedItemMessage } from '../lib/batchStop';
import { scalarText } from '../lib/scalarText';
import { useMemo, useRef, useState } from 'react';
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient, type UseQueryResult } from '@tanstack/react-query';
import type { Components } from 'react-markdown';
import {
  ArrowDown,
  ChevronDown,
  ChevronRight,
  CircleArrowUp,
  CircleCheck,
  Copy,
  Ellipsis,
  ExternalLink,
  File,
  FileCode2,
  FileText,
  Folder,
  FolderInput,
  FolderOpen,
  Github,
  Globe,
  Package,
  Pencil,
  Power,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Trash2,
  TriangleAlert,
} from 'lucide-react';
import {
  api,
  isConnectionLost,
  type AuditResult,
  type CLISkill,
  type DiffTarget,
  type Skill,
  type SyncMatrixEntry,
} from '../api/client';
import RelatedLocations from '../components/audit/RelatedLocations';
import { gitRefs } from '../api/hubDrafts';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { clearAuditCache } from '../lib/auditCache';
import { commandFailure, sourceCommand, type CLIFailure } from '../lib/cliCommand';
import { SEV, parseFindings, thresholdOf } from '../lib/auditMessage';
import { parseSkillMarkdown } from '../lib/frontmatter';
import { formatVersion } from '../lib/format';
import { isMarkdown } from '../lib/highlight';
import { parseRemoteURL } from '../lib/parseRemoteURL';
import { resourceHref, resourceId } from '../lib/resourceNames';
import { canUninstall, repoOf, sourceLinkOf } from '../lib/resourceGrouping';
import { targetFilterPatch } from '../lib/targetFilter';
import { useSyncMatrix } from '../hooks/useSyncMatrix';
import Switch from '../components/Switch';
import { projectUrl } from '../components/projects/projectView';
import { receivesSkill } from '../components/sync/syncView';
import { previewReason } from '../components/targets/targetView';
import { formatDateTime, formatNumber, formatRelativeTime, useI18n, useT, plural } from '../i18n';
import AgentTile from '../components/AgentTile';
import Button from '../components/Button';
import CLIUpdateDialog from '../components/CLIUpdateDialog';
import ConfirmDialog from '../components/ConfirmDialog';
import DialogHeader from '../components/DialogHeader';
import DialogShell from '../components/DialogShell';
import EmptyState from '../components/EmptyState';
import FindingList from '../components/FindingList';
import PageHeader from '../components/PageHeader';
import Reveal from '../components/Reveal';
import CodeView from '../components/CodeView';
import { CODE_EXT, fileTree } from '../lib/fileTree';
import MarkdownView, { ViewToggle } from '../components/MarkdownView';
import { SkillDetailSkeleton } from '../components/Skeleton';
import Spinner from '../components/Spinner';
import { LocalChanges } from '../components/FileDiffList';
import { Select } from '../components/Select';
import { refOptions } from '../components/hub/hubShared';
import { SkillContextMenu, type ContextMenuItem } from '../components/TargetMenu';
import { useToast } from '../components/Toast';
import { SkillEditor } from '../components/skill-editor';
import { UninstallDialog } from '../components/resources/UninstallDialog';
import { MoveDialog } from '../components/resources/MoveDialog';
import { useBundles } from '../components/bundles/useBundles';
import { canMove } from '../lib/moveFolders';
import {
  checkKey,
  hasUpdate,
  isForceRetryable,
  isMergeable,
  offBranchReason,
  updateUnits,
  useCheckStatuses,
} from './UpdatePage';
import { useDiffQuery, useSkillsQuery } from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import Tabs, { TabLink } from '../components/Tabs';

type Tab = 'doc' | 'files' | 'audit';

const SEV_RANK: Record<string, number> = { CRITICAL: 0, HIGH: 1, MEDIUM: 2, LOW: 3, INFO: 4 };

const str = (v: unknown) =>
  v == null
    ? ''
    : Array.isArray(v)
      ? v.map(scalarText).filter(Boolean).join(', ')
      : scalarText(v).trim();
const words = (s: string) => s.split(/\s+/).filter(Boolean).length;

export default function ResourceDetailPage() {
  const [searchParams] = useSearchParams();
  const { pathname } = useLocation();
  const name = decodeURIComponent(pathname.split('/')[2]);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [cliDialog, setCliDialog] = useState<{
    skill: CLISkill;
    canEnterCommand: boolean;
    failure?: CLIFailure;
  } | null>(null);
  const { toast } = useToast();
  const t = useT();
  const requestedKind =
    pathname.startsWith('/agents/') || searchParams.get('kind') === 'agent'
      ? 'agent'
      : searchParams.get('kind') === 'skill'
        ? 'skill'
        : undefined;
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.skills.detailOfKind(name!, requestedKind),
    queryFn: () => api.getResource(name!, requestedKind),
    staleTime: staleTimes.skills,
    enabled: !!name,
  });
  const allSkills = useSkillsQuery();
  const kind = data?.resource.kind;
  const auditQuery = useQuery({
    queryKey: queryKeys.audit.skillOfKind(name!, kind),
    // The server resolves skills by path under the source dir; nested skills have a flat name in the URL
    queryFn: () => api.auditSkill(kind === 'agent' ? name! : data!.resource.relPath, kind),
    staleTime: staleTimes.auditSkill,
    enabled: !!name && !!kind,
  });
  const [statuses, setStatuses] = useCheckStatuses();
  const [editing, setEditing] = useState(false);
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const [uninstalling, setUninstalling] = useState(false);
  // The skill being moved, kept as it was: the page's own data changes name under the dialog.
  const [moving, setMoving] = useState<Skill | null>(null);
  const movedTo = useRef<string | null>(null);
  const [updating, setUpdating] = useState(false);
  const [toggling, setToggling] = useState(false);
  const [blocked, setBlocked] = useState<string | null>(null);
  // A branch picked in the sidebar waits here for confirmation.
  const [branchTo, setBranchTo] = useState<string | null>(null);
  // The branch being switched to, kept while a force or skip-audit retry may follow.
  const [switchTo, setSwitchTo] = useState<string | null>(null);
  // ?changes=1 opens a modified skill with its edits shown.
  const [modified, setModified] = useState(() => searchParams.get('changes') === '1');
  // Merge only helps for local edits, not for the other skips force can resolve.
  const [canMerge, setCanMerge] = useState(true);
  const [raw, setRaw] = useState(false);

  const skillMaps = useMemo(() => {
    const byName = new Map<string, Skill>();
    const byFlat = new Map<string, Skill>();
    for (const s of allSkills.data?.resources ?? []) {
      byName.set(s.name, s);
      byFlat.set(s.flatName, s);
    }
    return { byName, byFlat };
  }, [allSkills.data]);

  // After a move the old name no longer loads, so the page falls to its loading or error view: the dialog is
  // drawn there too, and the page goes to the new name only when the dialog closes.
  const moveDialog = moving && (
    <MoveDialog
      skills={[moving]}
      all={allSkills.data?.resources ?? [moving]}
      onMoved={(results) => {
        movedTo.current = results.find((r) => r.success && r.flatName)?.flatName ?? null;
      }}
      onClose={() => {
        const flatName = movedTo.current;
        movedTo.current = null;
        setMoving(null);
        if (flatName) void navigate(resourceHref({ flatName, kind: 'skill' }), { replace: true });
      }}
    />
  );
  if (isPending)
    return (
      <>
        <SkillDetailSkeleton />
        {moveDialog}
      </>
    );
  if (error || !data) {
    return (
      <>
        <div className="ss-note bad">
          <TriangleAlert size={16} />
          <div className="flex-1">
            <b>{t('resourceDetail.error.failedToLoad')}</b> {error?.message}
          </div>
        </div>
        {moveDialog}
      </>
    );
  }

  const { resource, skillMdContent } = data;
  const files = data.files ?? [];
  const isAgent = resource.kind === 'agent';
  const listPath = isAgent ? '/agents' : '/skills';
  const { frontmatter, body } = parseSkillMarkdown(skillMdContent);
  const docName = isAgent ? resource.relPath.split('/').pop()! : 'SKILL.md';
  const unit = updateUnits(
    allSkills.data?.resources ?? [resource],
    resource.kind,
    allSkills.data?.linked_repos,
  ).find((u) => u.items.some((i) => resourceId(i) === resourceId(resource)));
  const check = statuses.get(checkKey(resource)) ?? { status: 'unchecked' as const };
  const updateAvailable = hasUpdate(check);
  const audit = auditQuery.data?.result;

  const requestedTab = searchParams.get('tab');
  const tab: Tab =
    requestedTab === 'audit' ? 'audit' : requestedTab === 'files' && !isAgent ? 'files' : 'doc';
  const tabSearch = (next: Tab, extra: Record<string, string | number> = {}) => {
    const p = new URLSearchParams();
    const k = searchParams.get('kind');
    if (k) p.set('kind', k);
    if (next !== 'doc') p.set('tab', next);
    for (const [key, v] of Object.entries(extra)) p.set(key, String(v));
    const s = p.toString();
    return s ? `?${s}` : pathname;
  };

  const refreshResource = () => invalidate(queryClient, 'skillsChanged');

  // The check result belongs to the whole update unit, so a repo marks every skill in it
  const markUpToDate = () => {
    const names = (unit?.items ?? [resource]).map(checkKey);
    const checkedAt = new Date().toISOString();
    setStatuses((prev) => {
      const next = new Map(prev);
      for (const n of names) next.set(n, { status: 'up-to-date', checkedAt });
      return next;
    });
  };

  const runUpdate = async (
    skipAudit: boolean,
    force = false,
    branch = switchTo ?? undefined,
    merge = false,
  ) => {
    setUpdating(true);
    try {
      const target = repoOf(resource) ?? resource.relPath;
      const res = await api.update({
        name: target,
        kind: resource.kind,
        skipAudit,
        force,
        branch,
        merge: merge || undefined,
      });
      const item = res.results[0];
      const retryable =
        item?.action === 'blocked' ||
        (item?.action === 'skipped' && isForceRetryable(item.message));
      if (!retryable) setSwitchTo(null);
      if (item?.code) {
        // The CLI's command needs approval, or failed: the dialog the Updates page shows.
        const { recorded, canEnterCommand } = await api.listCliSkills();
        const skill = recorded.find((s) => s.path === resource.relPath);
        if (skill) {
          const failure = commandFailure(item, skill.label, t) ?? undefined;
          setCliDialog({ skill, canEnterCommand, failure });
          return;
        }
      }
      if (item?.action === 'updated') {
        setBlocked(null);
        const auditInfo = item.auditRiskLabel
          ? ` · Security: ${item.auditRiskLabel.toUpperCase()}${item.auditRiskScore ? ` (${item.auditRiskScore}/100)` : ''}`
          : '';
        toast(
          branch
            ? t('resourceDetail.toast.switchedBranch', { name: resource.name, branch, auditInfo })
            : t('resourceDetail.toast.updated', {
                name: resource.name,
                message: item.message ?? '',
                auditInfo,
              }),
          'success',
        );
        // A merged item still differs from its install, so its check result stands.
        if (!merge) markUpToDate();
        clearAuditCache(queryClient);
        await (branch ? invalidate(queryClient, 'skillBranchSwitched') : refreshResource());
      } else if (item?.action === 'up-to-date') {
        toast(t('resourceDetail.toast.upToDate', { name: resource.name }), 'info');
        if (!merge) markUpToDate();
      } else if (item?.action === 'blocked') {
        setBlocked(item.message ?? '');
      } else if (item?.action === 'error') {
        toast(
          stoppedItemMessage(item.message, t) ?? t('resourceDetail.toast.updateFailed'),
          'error',
        );
      } else if (item?.action === 'skipped' && isForceRetryable(item.message)) {
        setCanMerge(isMergeable(item.message));
        setModified(true);
      } else {
        toast(
          offBranchReason(item?.message, t) ?? item?.message ?? t('resourceDetail.toast.skipped'),
          'warning',
        );
      }
    } catch (e) {
      setSwitchTo(null);
      if (isConnectionLost(e)) {
        toast(t('common.connectionLost'), 'error');
        void refreshResource();
      } else {
        toast((e as Error).message, 'error');
      }
    } finally {
      setUpdating(false);
    }
  };

  const toggleDisabled = async () => {
    setToggling(true);
    try {
      if (resource.disabled) await api.enableResource(resourceId(resource), resource.kind);
      else await api.disableResource(resourceId(resource), resource.kind);
      toast(
        t(resource.disabled ? 'resourceDetail.toast.enabled' : 'resourceDetail.toast.disabled', {
          name: resource.name,
        }),
        'success',
      );
      await invalidate(queryClient, 'skillsToggled');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setToggling(false);
    }
  };

  const openInEditor = async () => {
    try {
      const resp = await api.openSkillInEditor(resourceId(resource), { kind: resource.kind });
      toast(t('resourceDetail.toast.openedIn', { editor: resp.editor }), 'info');
    } catch (e) {
      toast((e as Error).message, 'error');
    }
  };

  if (editing) {
    return (
      <SkillEditor
        resource={resource}
        docName={docName}
        initialContent={skillMdContent}
        contentVersion={data.contentVersion}
        onBack={() => setEditing(false)}
        onSaved={async (next, contentVersion) => {
          queryClient.setQueryData(
            queryKeys.skills.detailOfKind(name!, requestedKind),
            (prev: unknown) =>
              prev && typeof prev === 'object'
                ? { ...prev, skillMdContent: next, contentVersion }
                : prev,
          );
          await invalidate(queryClient, 'skillEdited', name!);
          setEditing(false);
        }}
      />
    );
  }

  const menuItems: ContextMenuItem[] = [
    {
      key: 'open',
      label: t('resourceDetail.actions.openInEditor'),
      icon: <FolderOpen size={14} />,
      onSelect: openInEditor,
    },
    ...(unit && !resource.bundle && !updateAvailable && !updating
      ? [
          {
            key: 'update',
            label: t('resourceDetail.actions.update'),
            icon: <CircleArrowUp size={14} />,
            onSelect: () => runUpdate(false),
          },
        ]
      : []),
    {
      key: 'toggle',
      label: t(
        resource.disabled ? 'resourceDetail.actions.enable' : 'resourceDetail.actions.disable',
      ),
      icon: resource.disabled ? <CircleCheck size={14} /> : <Power size={14} />,
      onSelect: toggleDisabled,
    },
    ...(canMove(resource)
      ? [
          {
            key: 'move',
            label: t('move.menu.skill'),
            icon: <FolderInput size={14} />,
            onSelect: () => setMoving(resource),
          },
        ]
      : []),
    ...(canUninstall(resource)
      ? [
          {
            key: 'uninstall',
            label: t(
              resource.isInRepo && !sourceLinkOf(resource)
                ? 'resourceDetail.actions.uninstallRepo'
                : 'resourceDetail.actions.uninstall',
            ),
            icon: <Trash2 size={14} />,
            danger: true,
            onSelect: () => setUninstalling(true),
          },
        ]
      : []),
  ];

  const resolveSkillRef = (ref: string) =>
    skillMaps.byName.get(ref) ??
    skillMaps.byFlat.get(`${resource.flatName}__${ref.replace(/\//g, '__')}`);

  const md: Components = {
    a: ({ href, id, children }) => {
      if (href && !href.startsWith('http') && !href.startsWith('#')) {
        const ref = resolveSkillRef(href);
        if (ref) return <Link to={resourceHref(ref)}>{children}</Link>;
        const file = files.find((f) => f === href || f.endsWith('/' + href));
        if (file && !isAgent) return <Link to={tabSearch('files', { file })}>{children}</Link>;
      }
      if (href?.startsWith('#'))
        return (
          <a href={href} id={id}>
            {children}
          </a>
        );
      return (
        <a href={href} target="_blank" rel="noopener noreferrer">
          {children}
        </a>
      );
    },
  };

  const findingCount = audit?.findings.filter((f) => !f.acknowledged).length ?? 0;
  const tabs = (
    <Tabs aria-label={t('resourceDetail.tabs.label')} className="!border-b-0">
      <TabLink to={tabSearch('doc')} on={tab === 'doc'}>
        {docName}
      </TabLink>
      {!isAgent && (
        <TabLink to={tabSearch('files')} on={tab === 'files'} count={files.length}>
          {t('resourceDetail.tabs.files')}
        </TabLink>
      )}
      <TabLink
        to={tabSearch('audit')}
        on={tab === 'audit'}
        count={findingCount > 0 ? findingCount : undefined}
      >
        {t('resourceDetail.tabs.audit')}
      </TabLink>
    </Tabs>
  );

  const description = str(frontmatter.description);

  return (
    <>
      <div className="animate-page-in">
        <PageHeader
          crumbs={[
            { label: t(isAgent ? 'layout.nav.agents' : 'layout.nav.skills'), to: listPath },
            { label: resource.name },
          ]}
          title={resource.name}
          mono
          subtitle={
            description && <span className="block max-w-[640px] truncate">{description}</span>
          }
          actions={
            <>
              <button
                type="button"
                className="ss-ib"
                aria-label={t('resourceDetail.actions.more')}
                onClick={(e) => {
                  const r = e.currentTarget.getBoundingClientRect();
                  setMenu({ x: r.left, y: r.bottom + 4 });
                }}
              >
                <Ellipsis size={16} />
              </button>
              {/* A plugin's skill changes from Plugins: an edited skill no longer updates with it. */}
              {resource.bundle ? (
                <Link to="/plugins" className="ss-tag inline-flex items-center gap-1">
                  <Package size={12} />
                  {t('bundle.manage.managedBy', { name: resource.bundle })}
                </Link>
              ) : (
                <Button variant="secondary" onClick={() => setEditing(true)}>
                  <Pencil size={15} />
                  {t('resourceDetail.actions.edit')}
                </Button>
              )}
              {/* Also shown while an update started from the menu runs, so it has visible progress */}
              {unit && !resource.bundle && (updateAvailable || updating) && (
                <Button variant="primary" loading={updating} onClick={() => runUpdate(false)}>
                  {!updating && <CircleArrowUp size={15} />}
                  {t('resourceDetail.actions.update')}
                </Button>
              )}
            </>
          }
        />

        {resource.disabled && (
          <div className="ss-note warn mb-5">
            <Power size={16} />
            <div className="flex-1">
              {t(isAgent ? 'resourceDetail.disabled.agent' : 'resourceDetail.disabled.skill')}
            </div>
            <Button variant="secondary" size="sm" loading={toggling} onClick={toggleDisabled}>
              {t('resourceDetail.actions.enable')}
            </Button>
          </div>
        )}

        {tab === 'doc' ? (
          <div className="grid grid-cols-1 items-start gap-8 lg:grid-cols-[minmax(0,1fr)_330px]">
            <div className="flex min-w-0 flex-col gap-[18px]">
              <div className="ss-tabbar !border-b-0">
                {tabs}
                {skillMdContent.trim() && <ViewToggle raw={raw} onChange={setRaw} />}
              </div>
              {!skillMdContent.trim() ? (
                <div className="ss-box !px-[30px] !py-[26px] text-ink-3">
                  {t('resourceDetail.noContent')}
                </div>
              ) : raw ? (
                // Markdown wraps, so the page scrolls instead of a nested box
                <CodeView content={skillMdContent} lang="md" className="min-h-[330px]" />
              ) : (
                <div className="ss-box !px-[30px] !py-[26px]">
                  <MarkdownView size="lg" components={md}>
                    {body.trim() ? body : skillMdContent}
                  </MarkdownView>
                </div>
              )}
            </div>
            {/* Stays in view while a long SKILL.md scrolls; scrolls on its own when the targets outgrow
              the viewport. Padded by what it is pulled out by, so the scroll box does not clip shadows */}
            <div className="sticky top-6 -mb-2 -mr-2 flex max-h-[calc(100vh-3rem)] flex-col gap-7 overflow-y-auto pb-2 pr-2">
              <MetaBox
                resource={resource}
                frontmatter={frontmatter}
                body={body}
                fileCount={files.length}
                check={check}
                audit={audit}
                auditPending={auditQuery.isPending}
                auditHref={tabSearch('audit')}
                branchBusy={updating}
                onBranch={setBranchTo}
              />
              {!resource.disabled && <TargetsSection resource={resource} />}
            </div>
          </div>
        ) : (
          <div className="flex flex-col gap-5">
            {tabs}
            {tab === 'files' ? (
              <FilesTab
                resource={resource}
                files={files}
                skillMd={skillMdContent}
                tabSearch={tabSearch}
                components={md}
                raw={raw}
                onRaw={setRaw}
              />
            ) : (
              <AuditTab query={auditQuery} files={files} tabSearch={tabSearch} />
            )}
          </div>
        )}

        <SkillContextMenu
          open={!!menu}
          anchorPoint={menu ?? undefined}
          items={menuItems}
          onClose={() => setMenu(null)}
        />
        {uninstalling && (
          <UninstallDialog
            kind={resource.kind}
            selection={[resource]}
            all={allSkills.data?.resources ?? [resource]}
            onClose={(removed) => {
              setUninstalling(false);
              if (removed) void navigate(listPath);
            }}
          />
        )}
        <ConfirmDialog
          open={modified}
          title={t('update.check.dirty')}
          message={
            <>
              {t('resourceDetail.modified.message', { name: resource.name })}
              {canMerge && !switchTo && ` ${t('resourceDetail.modified.mergeHint')}`}
              {/* Local changes can be listed for skills only. */}
              {modified && resource.kind === 'skill' && <LocalChanges relPath={resource.relPath} />}
            </>
          }
          confirmText={t('update.tab.force')}
          variant="danger"
          wide
          loading={updating}
          extraAction={
            // A branch switch replaces the skill with another branch: nothing to merge into.
            canMerge && !switchTo
              ? {
                  label: t('update.updating.merge'),
                  onClick: () =>
                    void runUpdate(false, false, undefined, true).then(() => setModified(false)),
                }
              : undefined
          }
          onConfirm={() => runUpdate(false, true).then(() => setModified(false))}
          onCancel={() => {
            setModified(false);
            setSwitchTo(null);
          }}
        />
        <ConfirmDialog
          open={branchTo !== null}
          title={t('resourceDetail.branch.title')}
          message={t('resourceDetail.branch.message', {
            name: resource.name,
            branch: branchTo ?? '',
          })}
          confirmText={t('resourceDetail.branch.confirm')}
          loading={updating}
          onConfirm={() => {
            const branch = branchTo!;
            setSwitchTo(branch);
            void runUpdate(false, false, branch).then(() => setBranchTo(null));
          }}
          onCancel={() => setBranchTo(null)}
        />
        {blocked !== null && (
          <BlockedDialog
            name={resource.name}
            message={blocked}
            loading={updating}
            onSkip={() => runUpdate(true)}
            onClose={() => {
              setBlocked(null);
              setSwitchTo(null);
            }}
          />
        )}
      </div>
      {moveDialog}
      {cliDialog && (
        <CLIUpdateDialog
          {...cliDialog}
          onClose={() => setCliDialog(null)}
          onDone={() => {
            setCliDialog(null);
            markUpToDate();
            toast(
              t('cliSkills.done', { name: resource.name, cli: cliDialog.skill.label }),
              'success',
            );
            clearAuditCache(queryClient);
            void refreshResource();
          }}
        />
      )}
    </>
  );
}

/* -- Sidebar -------------------------------------- */

/** Picks the branch to reinstall a skill from; the branches are listed once someone reaches for it. */
function BranchPicker({
  resource,
  busy,
  onPick,
}: {
  resource: Skill;
  busy: boolean;
  onPick: (branch: string) => void;
}) {
  const t = useT();
  const source = resource.source ?? '';
  const [wanted, setWanted] = useState(false);
  const refs = useQuery({
    queryKey: queryKeys.hub.gitRefs(source),
    queryFn: () => gitRefs(source),
    enabled: wanted,
    staleTime: staleTimes.refs,
  });
  const current = resource.branch ?? '';
  return (
    <div onPointerDownCapture={() => setWanted(true)} onFocusCapture={() => setWanted(true)}>
      <Select
        size="sm"
        align="end"
        ariaLabel={t('resourceDetail.meta.branch')}
        value={current}
        // The default branch is sent by name, since an empty branch keeps the recorded one.
        onChange={(v) => {
          const branch = v || refs.data?.defaultBranch;
          if (branch && branch !== current) onPick(branch);
        }}
        options={refOptions(t, refs.data && { ...refs.data, tags: [] }, current, refs.isFetching)}
        disabled={busy}
      />
      {refs.isError && (
        <span className="mt-1 block text-xs text-bad">{(refs.error as Error).message}</span>
      )}
    </div>
  );
}

function MetaBox({
  resource,
  frontmatter,
  body,
  fileCount,
  check,
  audit,
  auditPending,
  auditHref,
  branchBusy,
  onBranch,
}: {
  resource: Skill;
  frontmatter: Record<string, unknown>;
  body: string;
  fileCount: number;
  check: { status: string; behind?: number };
  audit?: AuditResult;
  auditPending: boolean;
  auditHref: string;
  branchBusy: boolean;
  onBranch: (branch: string) => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { bundles } = useBundles({ check: false });
  const isAgent = resource.kind === 'agent';
  const remote = parseRemoteURL(resource.repoUrl ?? resource.source);
  const compact = new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 });
  const always = Math.round(
    (str(frontmatter.description).length + str(frontmatter.when_to_use).length) / 4,
  );
  const onDemand = Math.round(body.trim().length / 4);
  const lineCount = body.trim() ? body.trim().split(/\r?\n/).length : 0;
  const behind = check.status === 'behind';
  const updateNote =
    behind || check.status === 'update-available'
      ? behind && check.behind
        ? t(plural('update.check.behind', check.behind), {
            count: formatNumber(check.behind, locale),
          })
        : t('update.check.updateAvailable')
      : '';
  const findings = audit?.findings.filter((f) => !f.acknowledged).length ?? 0;
  const accepted = (audit?.findings.length ?? 0) - findings;

  const rows: [string, React.ReactNode][] = [];
  const addRow = (label: string, value: React.ReactNode) => rows.push([label, value]);
  if (resource.bundle) {
    const bundle = bundles.find((b) => b.bundle.name === resource.bundle);
    addRow(
      t('resourceDetail.metadata.source'),
      <span className="inline-flex items-center gap-1.5">
        <Package size={14} className="shrink-0" />
        <span className="font-mono">{resource.bundle}</span>
        <span className="text-ink-3">plugin</span>
      </span>,
    );
    if (bundle?.state.version)
      addRow(
        t('resourceDetail.metadata.version'),
        <span className="font-mono">{bundle.state.version}</span>,
      );
  }
  if (resource.metadataVersion)
    addRow(
      t('resourceDetail.metadata.version'),
      <span className="font-mono" title={resource.metadataVersion}>
        {formatVersion(resource.metadataVersion)}
      </span>,
    );
  if (isAgent && str(frontmatter.model))
    addRow(
      t('resourceDetail.meta.model'),
      <span className="font-mono">{str(frontmatter.model)}</span>,
    );
  if (isAgent && str(frontmatter.tools))
    addRow(
      t('resourceDetail.meta.tools'),
      <span className="font-mono">{str(frontmatter.tools)}</span>,
    );
  if (!isAgent && String(frontmatter['disable-model-invocation']).toLowerCase() === 'true') {
    addRow(
      t('frontmatterEditor.group.invocation'),
      <span className="ss-tag" title={t('frontmatterEditor.field.disableModelInvocation.hint')}>
        manual only
      </span>,
    );
  }
  addRow(
    resource.bundle ? t('bundle.manage.from') : t('resourceDetail.metadata.source'),
    remote ? (
      <a
        href={remote.webURL ?? undefined}
        target="_blank"
        rel="noopener noreferrer"
        className="inline-flex max-w-full items-center gap-1.5 hover:underline"
      >
        {remote.platform === 'github' ? (
          <Github size={14} className="shrink-0" />
        ) : (
          <Globe size={14} className="shrink-0" />
        )}
        <span className="truncate font-mono">{remote.ownerRepo}</span>
        <ExternalLink size={12} className="shrink-0 text-ink-3" />
      </a>
    ) : resource.source ? (
      <bdi
        dir="ltr"
        className="block truncate font-mono rtl:text-right"
        title={sourceCommand(resource.source) ?? undefined}
      >
        {sourceCommand(resource.source) ?? resource.source}
      </bdi>
    ) : (
      t('resourceDetail.meta.local')
    ),
  );
  // A tracked repo changes branch on the Git Sync page; other remote skills reinstall from the branch picked here.
  if (!isAgent && remote && resource.source && !resource.isInRepo && !resource.bundle) {
    addRow(
      t('resourceDetail.meta.branch'),
      <BranchPicker resource={resource} busy={branchBusy} onPick={onBranch} />,
    );
  }
  if (resource.source || resource.isInRepo) {
    addRow(
      t('resourceDetail.meta.tracked'),
      resource.isInRepo
        ? resource.branch
          ? t('resourceDetail.meta.trackedBranch', { branch: resource.branch })
          : t('resourceDetail.meta.yes')
        : t('resourceDetail.meta.no'),
    );
  }
  if (resource.version || updateNote) {
    addRow(
      t('resourceDetail.meta.commit'),
      <>
        {resource.version && <span className="font-mono">{resource.version}</span>}
        {updateNote && (
          <span className="text-warn">
            {resource.version && ' · '}
            {updateNote}
          </span>
        )}
      </>,
    );
  }
  if (resource.installedAt)
    addRow(
      t('resourceDetail.metadata.installed'),
      formatDateTime(resource.installedAt, locale, { dateStyle: 'medium' }),
    );
  if (str(frontmatter.license))
    addRow(t('resourceDetail.manifest.license'), str(frontmatter.license));
  addRow(
    t('resourceDetail.metadata.path'),
    <bdi dir="ltr" className="block truncate font-mono rtl:text-right">
      {resource.relPath}
    </bdi>,
  );
  if (!isAgent) {
    addRow(
      t('resourceDetail.meta.size'),
      [
        t(fileCount === 1 ? 'resourceDetail.meta.file' : 'resourceDetail.meta.files', {
          count: fileCount,
        }),
        t(lineCount === 1 ? 'resourceDetail.meta.line' : 'resourceDetail.meta.lines', {
          count: compact.format(lineCount),
        }),
        t(plural('resourceDetail.meta.words', words(body)), { count: compact.format(words(body)) }),
      ].join(' · '),
    );
  }
  addRow(
    t('resourceDetail.meta.context'),
    t('resourceDetail.meta.contextValue', {
      always: compact.format(always),
      onDemand: compact.format(onDemand),
    }),
  );
  addRow(
    t('resourceDetail.tabs.audit'),
    auditPending ? (
      <span className="ss-st off">{t('resourceDetail.security.scanning')}</span>
    ) : audit ? (
      <Link
        to={auditHref}
        className={`ss-st hover:underline ${findings === 0 ? 'ok' : audit.isBlocked ? 'bad' : 'warn'}`}
      >
        {findings === 0
          ? t('resourceDetail.audit.noFindings')
          : t(findings === 1 ? 'resourceDetail.audit.finding' : 'resourceDetail.audit.findings', {
              count: findings,
            })}
        {accepted > 0 && ` · ${t(plural('audit.acceptedTag', accepted), { count: accepted })}`}
      </Link>
    ) : (
      <span className="ss-st off">—</span>
    ),
  );

  return (
    <div className="ss-box">
      <dl className="ss-kv">
        {rows.map(([label, value], i) => (
          <div key={`${i}:${label}`} className="contents">
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {resource.bundle && (
        <p className="mt-3 text-xs text-ink-3">
          {t('bundle.manage.detailNote', { name: resource.bundle })}{' '}
          <Link to="/plugins" className="text-link hover:underline">
            {t('bundle.manage.openInPlugins')}
          </Link>
        </p>
      )}
    </div>
  );
}

function TargetsSection({ resource }: { resource: Skill }) {
  const t = useT();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const isAgent = resource.kind === 'agent';
  const targetsQuery = useQuery({
    queryKey: queryKeys.targets.all,
    queryFn: () => api.listTargets(),
    staleTime: staleTimes.targets,
  });
  const { getSkillTargets, isLoading } = useSyncMatrix();
  const diffQuery = useDiffQuery({ enabled: !isAgent });
  const [pending, setPending] = useState<string | null>(null);

  const targets = [...(targetsQuery.data?.targets ?? [])].sort((a, b) =>
    a.name.localeCompare(b.name),
  );
  if (targets.length === 0 || isLoading) return null;

  const entries = new Map(
    getSkillTargets(resource.flatName)
      .filter((e) => (e.kind ?? 'skill') === resource.kind)
      .map((e) => [e.target, e]),
  );
  const rows = targets.map((target) => {
    const entry = entries.get(target.name);
    const action = diffQuery.data?.diffs
      .find((d) => d.target === target.name)
      ?.items.find((i) => i.skill === resource.flatName && (i.kind ?? 'skill') === 'skill')?.action;
    return { target, entry, action, on: !!entry && receivesSkill(entry) };
  });
  const supported = rows.filter((r) => r.entry);

  const toggle = async (row: (typeof rows)[number]) => {
    const patch =
      row.entry && targetFilterPatch(row.entry, row.target, resource.kind, resource.flatName);
    if (!patch) return;
    setPending(row.target.name);
    try {
      await api.updateTarget(row.target.name, patch);
      await invalidate(queryClient, 'skillTargetFilterChanged');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setPending(null);
    }
  };

  const label = (row: { entry?: SyncMatrixEntry; action?: string }) => {
    const { entry, action } = row;
    switch (entry?.status) {
      case 'synced':
        if (action === 'skip')
          return <span className="text-bad">{t('resourceDetail.targets.conflict')}</span>;
        if (action === 'link' || action === 'update')
          return <span className="text-warn">{t('resourceDetail.targets.notSynced')}</span>;
        return !isAgent && diffQuery.data ? t('resourceDetail.targets.linked') : null;
      case 'excluded':
        return t('resourceDetail.targets.excludedBy', { pattern: entry.reason });
      case 'not_included':
        return t('resourceDetail.targets.notIncluded');
      case 'skipped':
        return previewReason(t, entry, false);
      case 'skill_target_mismatch':
        return t('resourceDetail.targets.mismatch');
      case 'na':
        // Skills switched off for the target is 'na' too, but nothing syncs there.
        return t(receivesSkill(entry) ? 'resourceDetail.targets.symlink' : 'targets.skillsOff');
      default:
        return null;
    }
  };

  return (
    <section>
      <div className="ss-sec">
        <h2>{t('resourceDetail.targets.title')}</h2>
        <span className="ss-cnt">
          {t('resourceDetail.targets.count', {
            on: supported.filter((r) => r.on).length,
            total: supported.length,
          })}
        </span>
      </div>
      <div className="ss-list">
        {rows.map((row) => {
          if (!row.entry) {
            return (
              <div key={row.target.name} className="ss-r !min-h-11 opacity-55">
                <AgentTile target={row.target.name} iconSize={16} />
                <span className="min-w-0 flex-1 truncate">{row.target.name}</span>
                <span className="text-xs text-ink-3">
                  {t('resourceDetail.targets.noAgentSupport')}
                </span>
              </div>
            );
          }
          const patch = targetFilterPatch(row.entry, row.target, resource.kind, resource.flatName);
          const text = label(row);
          return (
            <div key={row.target.name} className="ss-r !min-h-[50px]">
              <AgentTile target={row.target.name} iconSize={16} />
              <div className="flex min-w-0 flex-1 flex-col gap-px">
                <span className="truncate font-semibold">{row.target.name}</span>
                {text && <span className="text-xs text-ink-3">{text}</span>}
              </div>
              <Switch
                checked={row.on}
                aria-label={row.target.name}
                disabled={!patch || pending !== null}
                className="disabled:cursor-not-allowed"
                onChange={() => toggle(row)}
              />
            </div>
          );
        })}
      </div>
      <p className="mt-2.5 text-[13px] text-ink-3">
        {t(isAgent ? 'resourceDetail.targets.footnoteAgent' : 'resourceDetail.targets.footnote')}
      </p>
      <ProjectsList
        resource={resource}
        diffs={diffQuery.data?.diffs}
        statusText={(entry, action) => label({ entry, action })}
      />
    </section>
  );
}

/** Project targets, one row per project. Their filters are set per project, so each row links to its page instead of toggling. */
export function ProjectsList({
  resource,
  diffs,
  statusText,
}: {
  resource: Skill;
  diffs: DiffTarget[] | undefined;
  statusText: (entry: SyncMatrixEntry, action: string | undefined) => React.ReactNode;
}) {
  const t = useT();
  const { getSkillTargets } = useSyncMatrix();
  const { data } = useQuery({
    queryKey: queryKeys.targets.projects,
    queryFn: () => api.listTargets('projects'),
    staleTime: staleTimes.targets,
  });
  const entries = new Map(
    getSkillTargets(resource.flatName)
      .filter((e) => (e.kind ?? 'skill') === resource.kind)
      .map((e) => [e.target, e]),
  );
  const byProject = new Map<
    string,
    {
      name: string;
      path: string;
      rows: { target: string; entry: SyncMatrixEntry; action?: string }[];
    }
  >();
  for (const target of data?.targets ?? []) {
    const entry = entries.get(target.name);
    if (!entry || !target.project) continue;
    const action = diffs
      ?.find((d) => d.target === target.name)
      ?.items.find(
        (i) => (i.source ?? i.skill) === resource.flatName && (i.kind ?? 'skill') === resource.kind,
      )?.action;
    const project = byProject.get(target.project) ?? {
      name: target.name.slice(0, target.name.lastIndexOf('@')),
      path: target.project,
      rows: [],
    };
    project.rows.push({ target: target.name, entry, action });
    byProject.set(target.project, project);
  }
  const projects = [...byProject.values()].sort((a, b) => a.name.localeCompare(b.name));
  if (projects.length === 0) return null;
  const on = (p: (typeof projects)[number]) => p.rows.some((r) => receivesSkill(r.entry));

  return (
    <>
      <div className="ss-sec mt-6">
        <h2>{t('resourceDetail.projects.title')}</h2>
        <span className="ss-cnt">
          {t('resourceDetail.targets.count', {
            on: projects.filter(on).length,
            total: projects.length,
          })}
        </span>
      </div>
      <div className="ss-list">
        {projects.map((p) => {
          // One status per project: the first target that needs attention, else the first one.
          const shown = p.rows.find((r) => r.entry.status !== 'synced' || r.action) ?? p.rows[0];
          return (
            <Link
              key={p.path}
              to={projectUrl(p.path, resource.kind === 'agent' ? 'agents' : undefined)}
              className="ss-r !min-h-[50px] hover:bg-sunken"
            >
              <span className="ss-stack shrink-0">
                {p.rows.map((r) => (
                  <AgentTile key={r.target} target={r.target} iconSize={14} title={r.target} />
                ))}
              </span>
              <div className="flex min-w-0 flex-1 flex-col gap-px">
                <span className="truncate font-semibold">{p.name}</span>
                <span className="text-xs text-ink-3">
                  {shown.entry.status === 'not_included'
                    ? t('resourceDetail.projects.notIncluded')
                    : statusText(shown.entry, shown.action)}
                </span>
              </div>
              <ChevronRight size={16} className="shrink-0 text-ink-3" />
            </Link>
          );
        })}
      </div>
      <p className="mt-2.5 text-[13px] text-ink-3">{t('resourceDetail.projects.footnote')}</p>
    </>
  );
}

/* -- Files ---------------------------------------- */

function FilesTab({
  resource,
  files,
  skillMd,
  tabSearch,
  components,
  raw,
  onRaw,
}: {
  resource: Skill;
  files: string[];
  skillMd: string;
  tabSearch: (tab: Tab, extra?: Record<string, string | number>) => string;
  components: Components;
  raw: boolean;
  onRaw: (raw: boolean) => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const sorted = useMemo(() => {
    const rest = files.filter((f) => f !== 'SKILL.md').sort((a, b) => a.localeCompare(b));
    return ['SKILL.md', ...rest];
  }, [files]);
  const requested = searchParams.get('file');
  const selected = requested && sorted.includes(requested) ? requested : 'SKILL.md';
  const line = Number(searchParams.get('line')) || 0;

  const fileQuery = useQuery({
    queryKey: queryKeys.skills.file(resource.flatName, selected),
    queryFn: () => api.getSkillFile(resource.flatName, selected),
    enabled: selected !== 'SKILL.md',
  });
  const content = selected === 'SKILL.md' ? skillMd : fileQuery.data?.content;
  const markdown = isMarkdown(selected);
  // A line link (from an audit finding) only makes sense in the raw view
  const showRaw = !markdown || raw || line > 0;
  const setView = (next: boolean) => {
    onRaw(next);
    if (!next && line > 0) void navigate(tabSearch('files', { file: selected }), { replace: true });
  };

  const tree = fileTree(sorted);

  const copyPath = () => {
    void copyText(`${resource.sourcePath}/${selected}`).then(
      () => toast(t('skillEditor.toast.pathCopied'), 'info'),
      () => toast(t('memory.copyFailed'), 'error'),
    );
  };

  return (
    <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[240px_minmax(0,1fr)]">
      <div className="flex flex-col gap-0.5">
        {tree.map((row) => {
          const Icon = row.folder
            ? Folder
            : row.label.endsWith('.md')
              ? FileText
              : CODE_EXT.test(row.label)
                ? FileCode2
                : File;
          const inner = (
            <>
              <Icon size={15} className="shrink-0" />
              <span className="truncate font-mono text-[13px]">{row.label}</span>
            </>
          );
          const style = { paddingLeft: 10 + row.depth * 20 };
          return row.folder ? (
            <div key={row.path} className="ss-nv" style={style}>
              {inner}
            </div>
          ) : (
            <Link
              key={row.path}
              to={tabSearch('files', { file: row.path })}
              replace
              className={`ss-nv ${row.path === selected ? 'on' : ''}`}
              style={style}
            >
              {inner}
            </Link>
          );
        })}
        <p className="ml-2.5 mt-3 text-xs text-ink-3">
          {t(sorted.length === 1 ? 'resourceDetail.meta.file' : 'resourceDetail.meta.files', {
            count: sorted.length,
          })}
        </p>
      </div>
      {/* The viewer stays in view while a long file list scrolls the page. The height leaves room
          below for the scroll-to-top button (bottom right) */}
      <div className="sticky top-6 flex h-[calc(100vh-104px)] min-h-[360px] min-w-0 flex-col gap-2.5">
        <div className="flex min-h-8 items-center justify-between gap-3">
          <span dir="ltr" className="truncate font-mono text-[13px] font-semibold">
            {selected}
          </span>
          <div className="flex shrink-0 items-center gap-2">
            {markdown && content !== undefined && <ViewToggle raw={showRaw} onChange={setView} />}
            <Button variant="ghost" size="sm" onClick={copyPath}>
              <Copy size={14} />
              {t('skillEditor.copyPath')}
            </Button>
          </div>
        </div>
        {fileQuery.error ? (
          <div className="ss-note bad">
            <TriangleAlert size={16} />
            <div className="flex-1">{fileQuery.error.message}</div>
          </div>
        ) : content === undefined ? (
          <div className="ss-code grid min-h-0 flex-1 place-items-center">
            <Spinner />
          </div>
        ) : content.includes('\u0000') ? (
          <div className="ss-note">
            <File size={16} />
            <div className="flex-1">{t('resourceDetail.files.binary')}</div>
          </div>
        ) : showRaw ? (
          <CodeView content={content} lang={selected} line={line} className="min-h-0 flex-1" />
        ) : (
          <div className="ss-box min-h-0 flex-1 overflow-auto !shadow-none !px-7 !py-6">
            <MarkdownView size="lg" components={components}>
              {content}
            </MarkdownView>
          </div>
        )}
      </div>
    </div>
  );
}

/* -- Audit ---------------------------------------- */

function AuditTab({
  query,
  files,
  tabSearch,
}: {
  query: UseQueryResult<{ result: AuditResult }>;
  files: string[];
  tabSearch: (tab: Tab, extra?: Record<string, string | number>) => string;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const [toggled, setToggled] = useState<Set<number>>(new Set());
  const [rescanning, setRescanning] = useState(false);
  const [showAccepted, setShowAccepted] = useState(false);

  if (query.isPending)
    return (
      <div className="grid min-h-40 place-items-center">
        <Spinner />
      </div>
    );
  if (query.error) {
    return (
      <div className="ss-note bad">
        <TriangleAlert size={16} />
        <div className="flex-1">{query.error.message}</div>
      </div>
    );
  }

  const { findings, threshold, isBlocked } = query.data.result;
  const rescanNow = async () => {
    setRescanning(true);
    // A scan usually takes milliseconds and returns the same result, so hold the spinner and report the outcome
    const [res] = await Promise.all([
      query.refetch(),
      new Promise((r) => window.setTimeout(r, 600)),
    ]);
    setRescanning(false);
    if (res.error) {
      toast(res.error.message, 'error');
      return;
    }
    const count = res.data?.result.findings.filter((f) => !f.acknowledged).length ?? 0;
    const key = count === 0 ? 'rescanClean' : count === 1 ? 'rescanFinding' : 'rescanFindings';
    toast(t(`resourceDetail.audit.${key}`, { count }), count === 0 ? 'success' : 'warning');
  };
  const busy = rescanning || query.isFetching;
  const rescan = (
    <Button variant="secondary" size="sm" loading={busy} onClick={rescanNow}>
      {!busy && <RefreshCw size={14} />}
      {t('resourceDetail.audit.scanAgain')}
    </Button>
  );
  const scanned = t('resourceDetail.audit.scanned', {
    time: formatRelativeTime(query.dataUpdatedAt, locale),
    threshold,
  });

  if (findings.length === 0) {
    return (
      <EmptyState
        icon={ShieldCheck}
        title={t('resourceDetail.audit.noFindings')}
        description={scanned}
        action={rescan}
      />
    );
  }

  // Findings accepted earlier no longer block, so they wait behind their own expander.
  const bySeverity = [...findings].sort((a, b) => SEV_RANK[a.severity] - SEV_RANK[b.severity]);
  const openCount = bySeverity.filter((f) => !f.acknowledged).length;
  const sorted = [
    ...bySeverity.filter((f) => !f.acknowledged),
    ...bySeverity.filter((f) => f.acknowledged),
  ];
  const accepted = sorted.length - openCount;
  // At or above the block threshold starts open; toggling flips that default
  const defaultOpen = (i: number) =>
    !sorted[i].acknowledged &&
    (i === 0 || SEV_RANK[sorted[i].severity] <= (SEV_RANK[threshold.toUpperCase()] ?? -1));
  const flip = (i: number) =>
    setToggled((prev) => {
      const next = new Set(prev);
      if (!next.delete(i)) next.add(i);
      return next;
    });

  const findingRow = (f: (typeof sorted)[number], i: number) => {
    const open = defaultOpen(i) !== toggled.has(i);
    const where = [
      f.file && (f.line ? `${f.file}:${f.line}` : f.file),
      f.ruleId && t('resourceDetail.audit.rule', { id: f.ruleId }),
    ]
      .filter(Boolean)
      .join(' · ');
    return (
      <div key={i} className={`ss-r !items-start !py-3.5 ${f.acknowledged ? 'bg-sunken/40' : ''}`}>
        <button
          type="button"
          aria-expanded={open}
          className={`flex min-w-0 flex-1 cursor-pointer items-start gap-3 text-left ${f.acknowledged ? 'opacity-75' : ''}`}
          onClick={() => flip(i)}
        >
          <span className="w-[74px] shrink-0 pt-px">
            <span
              className={`ss-sev ${f.acknowledged ? '!bg-sunken !text-ink-3 line-through' : SEV[f.severity]}`}
            >
              {f.severity}
            </span>
          </span>
          <span className="flex min-w-0 flex-1 flex-col gap-2">
            <span className="font-semibold">{f.message}</span>
            {open && f.snippet && (
              <span className="ss-code block !overflow-x-auto !py-2.5">
                {f.line > 0 && <span className="ln">{f.line}</span>}
                {f.snippet}
              </span>
            )}
            {f.severityContext === 'python-inert' && (
              <span className="flex items-start gap-1.5 text-xs text-ink-2">
                <ArrowDown size={14} aria-hidden="true" className="mt-0.5 shrink-0" />
                {t('audit.severityContext.pythonInert')}
              </span>
            )}
            {f.acknowledged && (
              <span className="flex items-start gap-1.5 text-xs font-medium text-ok">
                <ShieldCheck size={14} aria-hidden="true" className="mt-0.5 shrink-0" />
                {t('audit.accepted')}
              </span>
            )}
            {where && (
              <span dir="auto" className="truncate font-mono text-xs text-ink-3 rtl:text-right">
                {where}
              </span>
            )}
            {open && !!f.relatedLocations?.length && (
              <RelatedLocations locations={f.relatedLocations} inline />
            )}
          </span>
          {!open && <ChevronDown size={16} className="mt-0.5 shrink-0 text-ink-3" />}
        </button>
        {open && files.includes(f.file) && (
          <Link
            to={tabSearch('files', { file: f.file, ...(f.line ? { line: f.line } : {}) })}
            className="ss-btn sm"
          >
            {t('resourceDetail.audit.openFile')}
          </Link>
        )}
      </div>
    );
  };

  return (
    <>
      {isBlocked && (
        <div className="ss-note bad">
          <ShieldAlert size={16} />
          <div className="flex-1">{t('resourceDetail.audit.blocked', { threshold })}</div>
          {rescan}
        </div>
      )}
      {!isBlocked && accepted > 0 && (
        <div className="ss-note ok">
          <ShieldCheck size={16} />
          <div className="flex-1">
            {t(plural('resourceDetail.audit.acceptedNote', accepted), {
              count: accepted,
              threshold,
            })}
          </div>
        </div>
      )}
      <div className="ss-list">
        {sorted.slice(0, openCount).map(findingRow)}
        {accepted > 0 && (
          <button
            type="button"
            className="ss-r w-full cursor-pointer gap-2 text-left text-[13px] font-semibold text-ok"
            aria-expanded={showAccepted}
            onClick={() => setShowAccepted((v) => !v)}
          >
            <ChevronRight
              size={14}
              aria-hidden="true"
              className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${showAccepted ? 'rotate-90' : ''}`}
            />
            {showAccepted
              ? t('resourceDetail.audit.hideAccepted')
              : t(plural('resourceDetail.audit.showAccepted', accepted), { count: accepted })}
          </button>
        )}
        <Reveal open={showAccepted} className="ss-rv">
          {showAccepted
            ? sorted.slice(openCount).map((f, i) => findingRow(f, openCount + i))
            : null}
        </Reveal>
      </div>
      <div className="flex items-center gap-3">
        <p className="flex-1 text-[13px] text-ink-3">{scanned}</p>
        {!isBlocked && rescan}
      </div>
    </>
  );
}

/* -- Dialogs -------------------------------------- */

function BlockedDialog({
  name,
  message,
  loading,
  onSkip,
  onClose,
}: {
  name: string;
  message: string;
  loading: boolean;
  onSkip: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const findings = parseFindings(message.split('\n'), false);
  const threshold = thresholdOf(message);
  const title = t('resourceDetail.blocked.title');
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      className="!max-w-[560px]"
      ariaLabel={title}
      preventClose={loading}
    >
      <DialogHeader
        title={title}
        subtitle={name}
        subtitleProps={{ className: 'font-mono text-[13px] text-ink-2' }}
        onClose={onClose}
        closeDisabled={loading}
      />
      <div className="db">
        <div className="ss-note bad">
          <TriangleAlert size={16} />
          <div className="flex-1">
            <b>{t('resourceDetail.blocked.notApplied')}</b>{' '}
            {threshold
              ? t('resourceDetail.blocked.reason', { threshold })
              : t('resourceDetail.blocked.reasonNoThreshold')}
          </div>
        </div>
        {findings.length > 0 && (
          <FindingList
            findings={findings}
            header={t('resourceDetail.blocked.findings')}
            showName={false}
          />
        )}
        <p className="text-[13px] text-ink-2">{t('resourceDetail.blocked.skipPrompt')}</p>
      </div>
      <div className="df">
        <Button variant="danger" loading={loading} onClick={onSkip}>
          {t('resourceDetail.blocked.skipAuditAndUpdate')}
        </Button>
        <span className="flex-1" />
        <Button variant="primary" onClick={onClose} disabled={loading}>
          {t('resourceDetail.blocked.keep')}
        </Button>
      </div>
    </DialogShell>
  );
}
