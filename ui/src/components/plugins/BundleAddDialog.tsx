import { useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, Package } from 'lucide-react';
import {
  bundlesApi,
  type BundleItem,
  type BundleListItem,
  type BundlePluginInfo,
} from '../../api/bundles';
import { targetMap, type PluginPackage, type PluginTargetDefinition } from '../../api/plugins';
import { useMcpQuery, useSkillsQuery } from '../../hooks/useSharedQueries';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { shortenPath } from '../../lib/paths';
import { useT, plural } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SectionNav, { type SectionGroup } from '../SectionNav';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import { useToast } from '../Toast';
import { mcpOrder, targetLabel } from '../mcp/mcpView';
import BundleReviewDialog from './BundleReviewDialog';
import { keyedText } from './outcomeText';
import {
  McpSection,
  NameSection,
  SkippedSection,
  SkillsSection,
  TargetsSection,
  type BundleSection,
} from './BundleSections';
import {
  buildRequest,
  cleanInto,
  draftFromBundle,
  effectiveName,
  initialDraft,
  sameDeclaration,
  leaveOut,
  mentions,
  picked,
  takenServers,
  takenSkills,
  type BundleDraft,
} from './bundleSelection';
import SourceHint from './SourceHint';

interface Props {
  /** The name of a bundle to change: its source, plugin and selection come from the saved bundle, and its name is locked. */
  edit?: string;
  source?: string;
  sourceRef?: string;
  /** The plugin chosen in the "A plugin" tab, so the same one is open here. */
  plugin?: string;
  /** The Plugins page's packages, to warn about a plugin that is also installed as one. */
  packages?: Record<string, PluginPackage>;
  definitions?: PluginTargetDefinition[];
  /** Back to the "A plugin" tab; absent when editing a bundle. */
  onPlugin?: () => void;
  /** Back to the source step; absent when editing a bundle. */
  onBack?: () => void;
  onApplied?: () => void;
  onClose: () => void;
}

interface FrameProps {
  title: string;
  plugin?: BundlePluginInfo;
  source: string;
  busy: boolean;
  onPlugin?: () => void;
  onClose: () => void;
  /** The body and footer; a body with its own section list brings it, so the frame only keeps the strip. */
  children: ReactNode;
}

/** The dialog's header and the strip that swaps between the two ways to add a plugin. */
function Frame({ title, plugin, source, busy, onPlugin, onClose, children }: FrameProps) {
  const t = useT();
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      ariaLabel={title}
      maxWidth="6xl"
      padding="none"
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      <div className="flex shrink-0 items-center gap-3 border-b border-line px-[22px] pt-1 pb-3.5">
        <SegmentedControl<'plugin' | 'bundle'>
          value="bundle"
          onChange={(value) => value === 'plugin' && onPlugin?.()}
          options={[
            { value: 'plugin', label: t('bundle.add.tabPlugin'), disabled: !onPlugin || busy },
            { value: 'bundle', label: t('bundle.add.tabBundle') },
          ]}
        />
        <span className="ml-auto flex min-w-0 items-center gap-2.5">
          {plugin && (
            <>
              <span className="ss-cat plugin sm">
                <Package size={14} />
              </span>
              <span className="font-mono text-[13px] font-semibold">{plugin.name}</span>
              {plugin.version && <span className="ss-tag font-mono">{plugin.version}</span>}
            </>
          )}
          <span
            dir="ltr"
            className="min-w-0 truncate font-mono text-xs text-ink-3 rtl:text-right"
            title={source}
          >
            {shortenPath(source)}
          </span>
        </span>
      </div>
      {children}
    </DialogShell>
  );
}

/** Loading, a failed read, or the plugin to open: the states before there is a selection to make. */
function Waiting({
  children,
  onClose,
  onBack,
}: {
  children: ReactNode;
  onClose: () => void;
  onBack?: () => void;
}) {
  const t = useT();
  return (
    <>
      <div className="db">{children}</div>
      <div className="df">
        {onBack && (
          <Button variant="ghost" className="mr-auto" onClick={onBack}>
            {t('common.back')}
          </Button>
        )}
        <Button variant="ghost" onClick={onClose}>
          {t('common.cancel')}
        </Button>
      </div>
    </>
  );
}

const Failure = ({ children }: { children: ReactNode }) => (
  <div role="alert" className="ss-note bad">
    <AlertCircle size={16} aria-hidden="true" />
    <span className="flex-1">{children}</span>
  </div>
);

/** Add a plugin's skills and MCP servers to the Skills and MCP lists, or change the choice of one already added. */
export default function BundleAddDialog({
  edit,
  source: given = '',
  sourceRef: givenRef,
  plugin: wanted = '',
  packages,
  definitions,
  onPlugin,
  onBack,
  onApplied,
  onClose,
}: Props) {
  const t = useT();
  const bundles = useQuery({ queryKey: queryKeys.bundles, queryFn: () => bundlesApi.list() });
  const saved = edit ? bundles.data?.bundles.find((b) => b.bundle.name === edit) : undefined;
  const source = saved?.bundle.source ?? given;
  const sourceRef = saved ? saved.bundle.sourceRef : givenRef;
  const discovery = useQuery({
    queryKey: queryKeys.bundleDiscover(source, sourceRef ?? '', edit ?? ''),
    queryFn: () => bundlesApi.discover(source, sourceRef || undefined, edit),
    enabled: !!source,
    retry: false,
    // A source is downloaded to be read, so switching tabs back and forth must not read it again.
    staleTime: 5 * 60 * 1000,
    refetchOnWindowFocus: false,
  });
  const [chosen, setChosen] = useState(wanted);
  const plugins = discovery.data?.plugins ?? [];
  const wantedName = saved?.bundle.plugin || chosen;
  const plugin =
    plugins.find((p) => p.name === wantedName) ?? (plugins.length === 1 ? plugins[0] : undefined);
  const title = t(edit ? 'bundle.add.editTitle' : 'plugins.add');
  const frame = { title, source, plugin, busy: false, onPlugin, onClose };

  // What each bundle already owns decides which names are taken, so both modes wait for the list.
  if (bundles.isError)
    return (
      <Frame {...frame}>
        <Waiting onClose={onClose}>
          <Failure>{(bundles.error as Error).message}</Failure>
        </Waiting>
      </Frame>
    );
  if (edit && bundles.data && !saved)
    return (
      <Frame {...frame}>
        <Waiting onClose={onClose}>
          <Failure>{t('bundle.add.notFound', { name: edit })}</Failure>
        </Waiting>
      </Frame>
    );
  if (discovery.isError)
    return (
      <Frame {...frame}>
        <Waiting onClose={onClose} onBack={onBack}>
          <Failure>{(discovery.error as Error).message}</Failure>
        </Waiting>
      </Frame>
    );
  if (!discovery.data || !bundles.data)
    return (
      <Frame {...frame}>
        <Waiting onClose={onClose} onBack={onBack}>
          <div className="flex flex-col gap-1.5">
            <p className="flex items-center gap-2 text-[13px] text-ink-2">
              <Spinner size="sm" />
              {t('plugins.discovering')}
            </p>
            <SourceHint active />
          </div>
        </Waiting>
      </Frame>
    );
  if (!plugin || plugin.problem)
    return (
      <Frame {...frame}>
        <Waiting onClose={onClose} onBack={onBack}>
          {plugin?.problem ? (
            <>
              <Failure>{t('bundle.add.problem', { plugin: plugin.name })}</Failure>
              <p className="text-[13px] text-ink-2">
                {keyedText(t, plugin.problemKey, plugin.problem, { plugin: plugin.name })}
              </p>
              {plugin.problemKey === 'bundle.add.problem.noManifest' && onPlugin && (
                <div>
                  <Button variant="secondary" size="sm" onClick={onPlugin}>
                    {t('bundle.add.problem.addWhole')}
                  </Button>
                </div>
              )}
            </>
          ) : (
            <div className="flex flex-col gap-2" role="radiogroup" aria-label={t('plugins.choose')}>
              <span className="text-[13px] font-semibold">{t('plugins.choose')}</span>
              <div className="ss-list !shadow-none">
                {plugins.map((p) => (
                  <button
                    key={p.name}
                    type="button"
                    role="radio"
                    aria-checked={false}
                    disabled={!!p.problem}
                    className="ss-choice"
                    onClick={() => setChosen(p.name)}
                  >
                    <span className="ss-chk rad" />
                    <span className="flex min-w-0 flex-1 flex-col gap-[3px]">
                      <span className="flex items-center gap-2">
                        <span className="font-mono text-[13px] font-semibold">{p.name}</span>
                        {p.version && <span className="ss-tag">{p.version}</span>}
                      </span>
                      {(p.problem || p.description) && (
                        <span
                          className={`text-[13px] leading-[1.45] ${p.problem ? 'text-bad' : 'text-ink-2'}`}
                        >
                          {p.problem
                            ? keyedText(t, p.problemKey, p.problem, { plugin: p.name })
                            : p.description}
                        </span>
                      )}
                    </span>
                  </button>
                ))}
              </div>
            </div>
          )}
        </Waiting>
      </Frame>
    );
  return (
    // Keyed by plugin, so choosing another starts from its own selection.
    <BundleEditor
      key={plugin.name}
      title={title}
      source={source}
      sourceRef={sourceRef}
      plugin={plugin}
      list={bundles.data?.bundles ?? []}
      owned={discovery.data.owned}
      saved={saved}
      packages={packages}
      definitions={definitions}
      onPlugin={onPlugin}
      onBack={onBack}
      onApplied={onApplied}
      onClose={onClose}
    />
  );
}

interface EditorProps {
  title: string;
  source: string;
  sourceRef?: string;
  plugin: BundlePluginInfo;
  list: BundleListItem[];
  /** The servers the edited bundle owns, as the server decides it (state, or identical on a fresh clone). */
  owned?: string[];
  saved?: BundleListItem;
  packages?: Record<string, PluginPackage>;
  definitions?: PluginTargetDefinition[];
  onPlugin?: () => void;
  onBack?: () => void;
  onApplied?: () => void;
  onClose: () => void;
}

interface Review {
  items: BundleItem[];
  failure: string;
  /** The audit stopped a skill when Apply ran. */
  blocked: boolean;
  /** The commit the result came from: "Add anyway" accepts the findings for it alone. */
  commit?: string;
  /** The edited bundle's declaration changes (such as what happens to items added later), even with no item to change. */
  redeclares: boolean;
}

function BundleEditor({
  title,
  source,
  sourceRef,
  plugin,
  list,
  owned,
  saved,
  packages,
  definitions,
  onPlugin,
  onBack,
  onClose,
  onApplied = onClose,
}: EditorProps) {
  const t = useT();
  const cache = useQueryClient();
  const { toast } = useToast();
  const skills = useSkillsQuery();
  const mcp = useMcpQuery();
  const [draft, setDraft] = useState<BundleDraft>(() =>
    saved ? draftFromBundle(plugin, saved.bundle) : initialDraft(plugin),
  );
  const patch = (change: Partial<BundleDraft>) => setDraft((prev) => ({ ...prev, ...change }));
  const [section, setSection] = useState<BundleSection>('skills');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [review, setReview] = useState<Review | null>(null);

  // The lists show what is already there: a skill or server this bundle did not put there is kept, never replaced.
  const owner = effectiveName(draft, plugin);
  const own = owned ?? list.find((b) => b.bundle.name === owner)?.installedMcps ?? [];
  const takenSkill = takenSkills(
    plugin,
    draft.into,
    (skills.data?.resources ?? []).filter((s) => s.kind === 'skill'),
    owner,
  );
  const takenServer = takenServers(plugin, Object.keys(mcp.data?.source.servers ?? {}), own);
  const chosen = picked(plugin, draft, takenSkill, takenServer);
  // A server the user already has under that name is theirs to rely on, so it is not missing.
  const warnings = mentions(plugin, { ...chosen, mcps: [...chosen.mcps, ...takenServer] });
  const total = chosen.skills.length + chosen.mcps.length;

  // Agents: the MCP page's own list, and the defaults a server follows when it has none of its own.
  const defaults = mcp.data?.source.targets ?? [];
  const agents = draft.targets ?? defaults;
  const offered = mcpOrder(mcp.data?.source.accounts).filter(
    (x) => mcp.data?.paths[x] || agents.includes(x),
  );
  // No Agent: ticked off (the CLI's --target none, allowed) or empty MCP defaults (the server refuses it).
  const noAgents = chosen.mcps.length > 0 && agents.length === 0;

  // Agents that already have this plugin installed as a plugin would load these skills twice.
  const labels = targetMap(definitions);
  const twice = Object.entries(packages?.[plugin.name]?.bindings ?? {})
    .filter(([, binding]) => binding)
    .map(([target]) => labels[target]?.label ?? target);

  const ready = !!skills.data && !!mcp.data;
  const canReview = ready && total > 0 && !busy;

  const request = (d: BundleDraft) =>
    buildRequest({ source, sourceRef }, plugin, d, takenSkill, takenServer);

  const run = async (d: BundleDraft, apply: boolean, acceptAudit = false) => {
    setBusy(true);
    setError('');
    try {
      // Apply follows a Review: it confirms the server changes it listed, and "Add anyway" the
      // findings, both for the commit shown, which the server holds them to. A plugin folder
      // without git has no commit; the server then requires that it still has none.
      const shown = apply ? review : null;
      const body = shown
        ? {
            ...request(d),
            confirmMcp: true,
            ...(shown.commit && { commit: shown.commit }),
            ...(acceptAudit && { acceptAudit }),
          }
        : request(d);
      const out = await (apply ? bundlesApi.apply(body) : bundlesApi.preview(body));
      const items = out.result?.items ?? [];
      // A failed apply can still have written part of it, so every apply refreshes.
      if (apply) {
        void invalidate(cache, 'bundlesChanged');
        for (const warning of out.result?.warnings ?? []) toast(warning, 'warning');
      }
      if (apply && !out.failure) {
        toast(t('bundle.add.done', { name: owner }), 'success');
        onApplied();
        return;
      }
      setReview({
        items,
        failure: out.failure,
        blocked: apply && items.some((i) => i.action === 'blocked'),
        commit: out.result?.commit,
        redeclares: !!saved && !!out.result && !sameDeclaration(saved.bundle, out.result.bundle),
      });
    } catch (e) {
      if (apply) void invalidate(cache, 'bundlesChanged');
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const leaveItOut = () => {
    if (!review) return;
    const next = leaveOut(plugin, draft, review.items);
    setDraft(next);
    const left = picked(plugin, next, takenSkill, takenServer);
    // Nothing else to add: back to the choice, with the skill gone from it.
    if (left.skills.length + left.mcps.length === 0) setReview(null);
    else void run(next, true);
  };

  const count = (n: number, of: number) => t('bundle.add.nav.of', { count: n, total: of });
  const modeText = (mode: BundleDraft['skillMode']) =>
    t(mode === 'include' ? 'bundle.add.nav.left' : 'bundle.add.nav.added');
  const skillsSummary =
    plugin.skills.length === 0
      ? t('bundle.add.nav.none')
      : [
          chosen.skills.length === 0
            ? t('bundle.add.nav.none')
            : count(chosen.skills.length, plugin.skills.length),
          modeText(draft.skillMode),
        ].join(' · ');
  const mentioning = new Set(warnings.flatMap((w) => w.skills)).size;
  const mcpSummary =
    plugin.mcpServers.length === 0
      ? t('bundle.add.nav.none')
      : [
          chosen.mcps.length === 0
            ? t('bundle.add.nav.none')
            : count(chosen.mcps.length, plugin.mcpServers.length),
          mentioning > 0
            ? t(plural('bundle.add.nav.mention', mentioning), { count: mentioning })
            : modeText(draft.mcpMode),
        ].join(' · ');
  const skipped = plugin.skipped?.length ?? 0;
  const folder = cleanInto(draft.into);
  const groups: SectionGroup[] = [
    {
      label: t('bundle.add.nav.from', { plugin: plugin.name }),
      items: [
        { id: 'skills', label: t('bundle.add.skills'), summary: skillsSummary },
        {
          id: 'mcp',
          label: t('bundle.add.mcp'),
          summary: mcpSummary,
          bad: warnings.length > 0,
        },
        {
          id: 'skipped',
          label: t('bundle.add.skipped'),
          summary: skipped
            ? t(plural('bundle.add.nav.items', skipped), { count: skipped })
            : t('bundle.add.nav.nothing'),
        },
      ],
    },
    {
      label: t('bundle.add.nav.to'),
      items: [
        {
          id: 'targets',
          label: t('bundle.add.targets'),
          summary: [
            plugin.skills.length > 0 && t('bundle.add.nav.skillsAll'),
            plugin.mcpServers.length > 0 &&
              t('bundle.add.nav.mcpAgents', {
                agents: t(plural('mcp.nav.agentCount', agents.length), { count: agents.length }),
              }),
          ]
            .filter(Boolean)
            .join(' · '),
          bad: noAgents,
        },
        {
          id: 'name',
          label: t('bundle.add.name'),
          summary: `${owner} · ${folder || t('bundle.add.nav.noFolder')}`,
        },
      ],
    },
  ];

  const common = { plugin, draft, patch, disabled: busy };
  const parts = [
    chosen.skills.length > 0 &&
      t(plural('bundle.add.sum.skills', chosen.skills.length), { count: chosen.skills.length }),
    chosen.mcps.length > 0 &&
      t(plural('bundle.add.sum.mcps', chosen.mcps.length), { count: chosen.mcps.length }),
  ].filter(Boolean);
  const summary =
    parts.length === 0
      ? t('bundle.add.sum.none')
      : t('bundle.add.sum', {
          things: parts.join(` ${t('bundle.add.and')} `),
          plugin: plugin.name,
        });

  if (review)
    return (
      <BundleReviewDialog
        name={owner}
        items={review.items}
        failure={review.failure}
        agents={agents.map(targetLabel).join(', ')}
        busy={busy}
        blocked={review.blocked}
        redeclares={review.redeclares}
        onBack={() => setReview(null)}
        onClose={onClose}
        onApply={() => void run(draft, true)}
        onLeaveOut={leaveItOut}
        onAcceptAudit={() => void run(draft, true, true)}
      />
    );

  return (
    <Frame
      title={title}
      plugin={plugin}
      source={source}
      busy={busy}
      onPlugin={onPlugin}
      onClose={onClose}
    >
      <div className="flex min-h-0 flex-col md:h-[600px] md:flex-row">
        <SectionNav
          label={t('bundle.add.nav.label')}
          groups={groups}
          active={section}
          onPick={(id) => setSection(id as BundleSection)}
        />
        <div key={section} className="db min-w-0 flex-1">
          {error && <Failure>{error}</Failure>}
          {(skills.isError || mcp.isError) && (
            <Failure>{((skills.error ?? mcp.error) as Error).message}</Failure>
          )}
          {section === 'skills' && <SkillsSection {...common} taken={takenSkill} twice={twice} />}
          {section === 'mcp' && <McpSection {...common} taken={takenServer} warnings={warnings} />}
          {section === 'skipped' && <SkippedSection plugin={plugin} />}
          {section === 'targets' && (
            <TargetsSection {...common} offered={offered} defaults={defaults} />
          )}
          {section === 'name' && <NameSection {...common} locked={!!saved} />}
        </div>
      </div>
      <div className="df">
        {onBack && (
          <Button variant="ghost" disabled={busy} onClick={onBack}>
            {t('common.back')}
          </Button>
        )}
        <span className="flex-1 text-[13px] text-ink-2">{summary}</span>
        <Button variant="ghost" disabled={busy} onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button loading={busy} disabled={!canReview} onClick={() => void run(draft, false)}>
          {t('plugins.preview')}
        </Button>
      </div>
    </Frame>
  );
}
