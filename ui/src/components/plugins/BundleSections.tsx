import { useMemo, useState, type ReactNode } from 'react';
import {
  Bot,
  Check,
  FileText,
  Plug,
  Puzzle,
  SquareTerminal,
  TriangleAlert,
  Webhook,
} from 'lucide-react';
import type { BundleMCPItem, BundlePluginInfo, BundleSkippedItem } from '../../api/bundles';
import { useT, plural } from '../../i18n';
import { TargetToggles } from '../mcp/TargetPicker';
import FolderPicker from '../FolderPicker';
import { useNewFolderStep } from '../useNewFolderStep';
import { useSkillsQuery } from '../../hooks/useSharedQueries';
import { existingFolders } from '../../lib/moveFolders';
import type { BundleDraft, NewMode } from './bundleSelection';

export type BundleSection = 'skills' | 'mcp' | 'skipped' | 'targets' | 'name';

/** The skipped parts' icon, by what the plugin has there. */
const skippedIcon = (kind: string) =>
  kind === 'mcp'
    ? Plug
    : kind === 'commands'
      ? SquareTerminal
      : kind === 'agents'
        ? Bot
        : kind === 'rules'
          ? FileText
          : Webhook;

/** Why a part is not added, in the reader's language. Only a kind the dashboard does not know shows the server's English. */
function skippedReason(t: ReturnType<typeof useT>, item: BundleSkippedItem) {
  switch (item.kind) {
    case 'mcp':
      return item.reason.includes('plugin files on disk')
        ? t('bundle.add.skipped.mcp')
        : item.reason;
    case 'extension':
    case 'hooks':
      return t('bundle.add.skipped.runs');
    case 'commands':
    case 'agents':
    case 'rules':
      return t('bundle.add.skipped.other');
    default:
      return item.reason;
  }
}

const Section = ({
  title,
  hint,
  children,
}: {
  title: string;
  hint?: string;
  children?: ReactNode;
}) => (
  <>
    <div className="ss-fld">
      <span className="text-[13px] font-semibold">{title}</span>
      {hint && <span className="hp">{hint}</span>}
    </div>
    {children}
  </>
);

/** What a plugin adds later: left out until picked, or taken unless unticked. */
function NewItems({
  label,
  mode,
  leave,
  add,
  disabled,
  onChange,
}: {
  label: string;
  mode: NewMode;
  leave: string;
  add: string;
  disabled: boolean;
  onChange: (mode: NewMode) => void;
}) {
  const t = useT();
  return (
    <div className="ss-fld">
      <span id={`new-${label}`} className="text-[13px] font-semibold">
        {label}
      </span>
      <div role="radiogroup" aria-labelledby={`new-${label}`} className="flex flex-col gap-0.5">
        {(['include', 'exclude'] as const).map((value) => {
          const on = mode === value;
          return (
            <button
              key={value}
              type="button"
              role="radio"
              aria-checked={on}
              className={`flex gap-2.5 rounded-[var(--r-inner)] px-3 py-2.5 text-left disabled:cursor-not-allowed disabled:opacity-60 ${on ? 'bg-sunken' : ''}`}
              onClick={() => onChange(value)}
              disabled={disabled}
            >
              <span className={`ss-chk rad mt-0.5 shrink-0 ${on ? 'on' : ''}`} />
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="text-[13px] font-semibold">
                  {t(value === 'include' ? 'bundle.add.leaveOut' : 'bundle.add.addThem')}
                </span>
                <span className="text-[13px] text-ink-2">{value === 'include' ? leave : add}</span>
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}

interface PickerItem {
  name: string;
  detail?: string;
}

/** The plugin's skills or servers as ticks; a taken one cannot be ticked. */
function Picker({
  items,
  on,
  taken,
  tile,
  wide,
  disabled,
  onChange,
}: {
  items: PickerItem[];
  on: string[];
  taken: Set<string>;
  tile: ReactNode;
  /** One column, for long details such as a command line. */
  wide?: boolean;
  disabled: boolean;
  onChange: (on: string[]) => void;
}) {
  const t = useT();
  return (
    <div className={`ss-checks ${wide ? '!grid-cols-1' : ''}`}>
      {items.map(({ name, detail }) => {
        const held = taken.has(name);
        const ticked = !held && on.includes(name);
        return (
          <button
            key={name}
            type="button"
            role="checkbox"
            aria-checked={ticked}
            disabled={disabled || held}
            onClick={() => onChange(ticked ? on.filter((x) => x !== name) : [...on, name])}
          >
            <span className={`ss-chk ${ticked ? 'on' : ''}`}>
              {ticked && <Check size={11} strokeWidth={3.5} />}
            </span>
            {tile}
            <span className="nm font-mono">{name}</span>
            {held ? (
              <span className="pt !text-warn">{t('bundle.add.inUse')}</span>
            ) : (
              detail && (
                <span className="pt" title={detail}>
                  {detail}
                </span>
              )
            )}
          </button>
        );
      })}
    </div>
  );
}

const PickerHead = ({
  label,
  count,
  total,
  all,
  disabled,
  onAll,
}: {
  label: string;
  count: number;
  total: number;
  all: boolean;
  disabled: boolean;
  onAll: () => void;
}) => {
  const t = useT();
  return (
    <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
      <span className="text-[13px] font-semibold">{label}</span>
      <span className="text-xs text-ink-3" aria-live="polite">
        {t('bundle.add.selected', { count, total })}
      </span>
      <button type="button" className="ss-more ml-auto" disabled={disabled} onClick={onAll}>
        {t(all ? 'resources.select.clear' : 'resources.select.selectAll')}
      </button>
    </div>
  );
};

const Note = ({ children }: { children: ReactNode }) => (
  <div role="note" className="ss-note warn">
    <TriangleAlert size={16} aria-hidden="true" />
    <span className="flex-1">{children}</span>
  </div>
);

const serverDetail = ({ server }: BundleMCPItem) =>
  server.url ?? [server.command, ...(server.args ?? [])].filter(Boolean).join(' ');

interface Common {
  plugin: BundlePluginInfo;
  draft: BundleDraft;
  patch: (change: Partial<BundleDraft>) => void;
  disabled: boolean;
}

export function SkillsSection({
  plugin,
  draft,
  patch,
  disabled,
  taken,
  twice,
}: Common & { taken: Set<string>; twice: string[] }) {
  const t = useT();
  const free = plugin.skills.filter((s) => !taken.has(s.name)).map((s) => s.name);
  const count = free.filter((name) => draft.skills.includes(name)).length;
  const all = free.length > 0 && count === free.length;
  const held = plugin.skills.filter((s) => taken.has(s.name)).map((s) => s.name);
  return (
    <>
      <Section
        title={t('bundle.add.skills')}
        hint={t('bundle.add.skillsHint', { plugin: plugin.name })}
      >
        {twice.length > 0 && (
          <Note>
            {t(plural('bundle.add.twice', twice.length), {
              agents: twice.join(', '),
              plugin: plugin.name,
            })}
          </Note>
        )}
      </Section>
      {plugin.skills.length === 0 ? (
        <p className="text-[13px] text-ink-3">{t('bundle.add.noSkills')}</p>
      ) : (
        <>
          <PickerHead
            label={t('bundle.add.fromPlugin')}
            count={count}
            total={plugin.skills.length}
            all={all}
            disabled={disabled || free.length === 0}
            onAll={() =>
              patch({
                skills: all
                  ? draft.skills.filter((name) => taken.has(name))
                  : [...new Set([...draft.skills, ...free])],
              })
            }
          />
          <Picker
            items={plugin.skills.map((s) => ({ name: s.name, detail: s.description }))}
            on={draft.skills}
            taken={taken}
            tile={
              <span className="ss-cat skill sm">
                <Puzzle size={14} />
              </span>
            }
            disabled={disabled}
            onChange={(skills) => patch({ skills })}
          />
          {held.length > 0 && (
            <p className="-mt-2 text-xs text-ink-3">
              {t(plural('bundle.add.skillTaken', held.length), { names: held.join(', ') })}
            </p>
          )}
          <NewItems
            label={t('bundle.add.newSkills', { plugin: plugin.name })}
            mode={draft.skillMode}
            leave={t('bundle.add.leaveSkills')}
            add={t('bundle.add.addSkills')}
            disabled={disabled}
            onChange={(skillMode) => patch({ skillMode })}
          />
        </>
      )}
    </>
  );
}

export function McpSection({
  plugin,
  draft,
  patch,
  disabled,
  taken,
  warnings,
}: Common & { taken: Set<string>; warnings: { server: string; skills: string[] }[] }) {
  const t = useT();
  const free = plugin.mcpServers.filter((m) => !taken.has(m.name)).map((m) => m.name);
  const count = free.filter((name) => draft.mcps.includes(name)).length;
  const all = free.length > 0 && count === free.length;
  const held = plugin.mcpServers.filter((m) => taken.has(m.name)).map((m) => m.name);
  return (
    <>
      <Section
        title={t('bundle.add.mcp')}
        hint={t('bundle.add.mcpHint', { plugin: plugin.name })}
      />
      {plugin.mcpServers.length === 0 ? (
        <p className="text-[13px] text-ink-3">{t('bundle.add.noMcp')}</p>
      ) : (
        <>
          <PickerHead
            label={t('bundle.add.fromPlugin')}
            count={count}
            total={plugin.mcpServers.length}
            all={all}
            disabled={disabled || free.length === 0}
            onAll={() =>
              patch({
                mcps: all
                  ? draft.mcps.filter((name) => taken.has(name))
                  : [...new Set([...draft.mcps, ...free])],
              })
            }
          />
          <Picker
            items={plugin.mcpServers.map((m) => ({ name: m.name, detail: serverDetail(m) }))}
            on={draft.mcps}
            taken={taken}
            wide
            tile={
              <span className="ss-cat mcp sm">
                <Plug size={14} />
              </span>
            }
            disabled={disabled}
            onChange={(mcps) => patch({ mcps })}
          />
          {held.length > 0 && (
            <p className="-mt-2 text-xs text-ink-3">
              {t(plural('bundle.add.serverTaken', held.length), { names: held.join(', ') })}
            </p>
          )}
          {warnings.map(({ server, skills }) => (
            <Note key={server}>
              {t(plural('bundle.add.mentions', skills.length), {
                skills: skills.join(', '),
                server,
              })}
            </Note>
          ))}
          <NewItems
            label={t('bundle.add.newServers', { plugin: plugin.name })}
            mode={draft.mcpMode}
            leave={t('bundle.add.leaveServers')}
            add={t('bundle.add.addServers')}
            disabled={disabled}
            onChange={(mcpMode) => patch({ mcpMode })}
          />
        </>
      )}
    </>
  );
}

export function SkippedSection({ plugin }: { plugin: BundlePluginInfo }) {
  const t = useT();
  const skipped = plugin.skipped ?? [];
  return (
    <Section
      title={t('bundle.add.skipped')}
      hint={t('bundle.add.skippedHint', { plugin: plugin.name })}
    >
      {skipped.length === 0 ? (
        <p className="text-[13px] text-ink-3">{t('bundle.add.skippedNone')}</p>
      ) : (
        <div className="ss-list !shadow-none">
          {skipped.map((item) => {
            const Icon = skippedIcon(item.kind);
            return (
              <div
                key={`${item.kind}:${item.name}`}
                className="ss-r !min-h-11 !items-start !gap-3 !py-2.5"
              >
                <Icon size={15} className="mt-px shrink-0 text-ink-3" aria-hidden="true" />
                <span className="w-44 shrink-0 truncate font-mono text-xs" title={item.name}>
                  {item.name}
                </span>
                <span className="min-w-0 flex-1 text-xs leading-normal text-ink-2">
                  {skippedReason(t, item)}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </Section>
  );
}

export function TargetsSection({
  plugin,
  draft,
  patch,
  disabled,
  offered,
  defaults,
}: Common & { offered: readonly string[]; defaults: string[] }) {
  const t = useT();
  const shown = draft.targets ?? defaults;
  return (
    <>
      <Section title={t('bundle.add.targets')} hint={t('bundle.add.targetsHint')} />
      {plugin.skills.length > 0 && (
        <Section title={t('bundle.add.skills')} hint={t('bundle.add.skillTargetsHint')} />
      )}
      {plugin.mcpServers.length > 0 && (
        <div className="ss-fld">
          <div className="flex min-h-6 items-center gap-2">
            <span className="text-[13px] font-semibold">{t('bundle.add.mcp')}</span>
            <span className="text-xs text-ink-3">
              {t(plural('mcp.nav.agentCount', shown.length), { count: shown.length })}
            </span>
            {draft.targets === null ? (
              <span className="ss-tag">{t('mcp.usesDefaults')}</span>
            ) : (
              <button
                type="button"
                className="ss-more ml-auto"
                disabled={disabled}
                onClick={() => patch({ targets: null })}
              >
                {t('bundle.add.useDefaults')}
              </button>
            )}
          </div>
          {/* Columns, as the MCP dialog lays its Agents out. */}
          <div className="mt-1 grid grid-cols-2 gap-x-5 gap-y-3 sm:grid-cols-3">
            <TargetToggles
              offered={offered}
              selected={shown}
              disabled={disabled}
              onToggle={(target, on) =>
                patch({
                  targets: offered.filter((x) => (x === target ? on : shown.includes(x))),
                })
              }
            />
          </div>
        </div>
      )}
    </>
  );
}

export function NameSection({
  plugin,
  draft,
  patch,
  disabled,
  locked,
}: Common & { locked: boolean }) {
  const t = useT();
  // The same folder picker as installing a skill: an existing folder, or a new one made in place.
  const { data: skillsData } = useSkillsQuery();
  const skills = useMemo(
    () => (skillsData?.resources ?? []).filter((r) => r.kind === 'skill'),
    [skillsData],
  );
  const folders = useMemo(() => existingFolders(skills), [skills]);
  const [making, setMaking] = useState(false);
  const newFolder = useNewFolderStep({
    kind: 'skill',
    folders,
    rootCount: skills.length,
    skill: null,
    onUse: (path) => {
      patch({ into: path });
      setMaking(false);
    },
    onBack: () => setMaking(false),
  });
  return (
    <>
      <Section title={t('bundle.add.name')} hint={t('bundle.add.nameHint')} />
      <div className="ss-fld">
        <label htmlFor="bundle-name">{t('bundle.add.nameLabel')}</label>
        <span className="ss-inp">
          <input
            id="bundle-name"
            value={draft.name}
            onChange={(e) => patch({ name: e.target.value })}
            placeholder={plugin.name}
            disabled={disabled || locked}
            spellCheck={false}
          />
        </span>
        {locked && <span className="hp">{t('bundle.add.nameLocked')}</span>}
      </div>
      {making ? (
        <div className="flex flex-col gap-3.5">
          {newFolder.body}
          <div className="flex justify-end gap-2">{newFolder.foot}</div>
        </div>
      ) : (
        <FolderPicker
          label={t('bundle.add.into')}
          kind="skill"
          value={draft.into}
          onChange={(path) => patch({ into: path })}
          folders={folders}
          rootCount={skills.length}
          onNewFolder={(parent) => {
            newFolder.start(parent);
            setMaking(true);
          }}
          caption={t('bundle.add.intoHint')}
          hint="--into"
        />
      )}
    </>
  );
}
