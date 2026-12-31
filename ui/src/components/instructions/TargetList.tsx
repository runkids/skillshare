import { targetDisplay } from '../../lib/targetDisplay';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { ChevronRight, Search, TriangleAlert } from 'lucide-react';
import type {
  InstructionsMode,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import AgentStack from '../AgentStack';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import { targetLabel } from '../mcp/mcpView';
import Reveal from '../Reveal';
import RevealList from '../RevealList';
import { Select } from '../Select';
import Switch from '../Switch';
import Tooltip from '../Tooltip';
import type { ModeOption, RowHint } from './instructionsView';
import {
  blockMode,
  isProblem,
  modeOptions,
  needsSync,
  pickedMode,
  rowHint,
  statusLabel,
  statusTone,
  targetTrouble,
  usesOf,
} from './instructionsView';

// Past this many targets they are searched and grouped.
const MANY = 6;

type Group = 'stale' | 'connected' | 'own';
const GROUPS: { id: Group; tone: string }[] = [
  { id: 'stale', tone: 'warn' },
  { id: 'connected', tone: 'ok' },
  { id: 'own', tone: 'off' },
];
// Each row can come and go by itself, so it draws the line above it.
const LINE = '[border-top:var(--sep)]';

/** The targets of a shared file, one row each, below the line that sums them up. The ones in `front`
 *  always show; the rest, and whatever else the file is put in, open with the details. */
export default function TargetList({
  file,
  targets,
  fileLinks,
  busy,
  selected,
  onSelect,
  held,
  onToggle,
  onMode,
  onResolve,
  onPeek,
  onSync,
  front,
  frontRows,
  open,
  sought,
  tools,
  children,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  fileLinks: boolean;
  busy: boolean;
  selected: Set<string>;
  onSelect: (next: Set<string>) => void;
  /** Why the server refused a target, by name. */
  held: Record<string, string>;
  onToggle: (tg: SharedInstructionsTarget) => void;
  onMode: (tg: SharedInstructionsTarget, mode: InstructionsMode) => void;
  onResolve: (tg: SharedInstructionsTarget, action: 'collect' | 'reapply', block: boolean) => void;
  onPeek: (tg: SharedInstructionsTarget) => void;
  onSync: (tg: SharedInstructionsTarget) => void;
  front: SharedInstructionsTarget[];
  /** Other locations that show with them. */
  frontRows: ReactNode;
  /** The details are open. */
  open: boolean;
  /** What to do with all of them at once. */
  /** What the search starts with. */
  sought?: string;
  tools: { select: ReactNode; actions: ReactNode };
  /** Rows below the targets: other locations. */
  children: ReactNode;
}) {
  const t = useT();
  const name = file.name;
  const [query, setQuery] = useState(sought ?? '');
  const [opened, setOpened] = useState<Partial<Record<Group, boolean>>>({});
  // Only a click on a group moves it: groups open on arrival, or opened by a search, are just there.
  const [moves, setMoves] = useState(false);
  const list = (names: string[]) => names.join(t('instructions.shared.listSep'));
  const isOn = (tg: SharedInstructionsTarget) => !tg.same_as && usesOf(tg).includes(name);

  const hintText = (h: RowHint) => {
    switch (h.kind) {
      case 'sameAs':
        return t('instructions.hint.sameAs', { name: h.name });
      case 'folderLink':
        return t('instructions.hint.folderLink');
      case 'directory':
        return t('instructions.hint.directory');
      case 'notSynced':
        return t(
          h.mode === 'symlink' ? 'instructions.hint.missingLink' : 'instructions.hint.missingFile',
        );
      case 'noSource':
        return t('instructions.hint.noSource', { name });
      case 'gooseLink':
        return t('instructions.warning.goose_link');
      case 'tooLong':
        return t('instructions.shared.tooLong', {
          name,
          chars: file.chars.toLocaleString(),
          max: h.max.toLocaleString(),
        });
      case 'usesOther':
        return t('instructions.hint.usesOther', { name: h.name });
      case 'alsoUses':
        return t('instructions.hint.alsoUses', { names: list(h.names) });
      case 'drift':
        if (h.mode === 'import') return t('instructions.hint.driftImport');
        return pickedMode(h.mode) === 'symlink'
          ? t('instructions.hint.drift', { name })
          : t(blockMode(h.mode) ? 'instructions.row.driftBlock' : 'instructions.row.drift');
    }
  };

  /** How the target reads the file, or what is in the way. */
  const sentence = (tg: SharedInstructionsTarget): { text: string; warn?: boolean }[] => {
    const hint = rowHint(tg, file);
    if (hint && (isProblem(hint) || hint.kind === 'sameAs' || hint.kind === 'drift'))
      return [{ text: hintText(hint), warn: hint.kind !== 'sameAs' }];
    const also = hint ? [{ text: hintText(hint) }] : [];
    const a = tg.assigned.find((x) => x.name === name);
    if (!isOn(tg) || !a) return also.length ? also : [{ text: t('instructions.row.off') }];
    // The note under the row says what happened to an edited file.
    if (a.status === 'modified') return also;
    return [{ text: t(`instructions.row.how.${pickedMode(a.mode)}`) }, ...also];
  };

  const modeText = (o: ModeOption, tg: SharedInstructionsTarget) =>
    o.blocked
      ? t(`instructions.mode.blocked.${o.blocked}`, { target: tg.no_import ?? tg.name })
      : t(`instructions.mode.${o.mode}`, { name, file: fileName(tg.path) });

  const row = (tg: SharedInstructionsTarget) => {
    const on = isOn(tg);
    const a = tg.assigned.find((x) => x.name === name);
    const label = t('instructions.shared.switch', { target: tg.name, name });
    const behind = on && !a?.reason && ['not synced', 'drift'].includes(a?.status ?? '');
    return (
      <div className={`ss-r !block !p-0 ${LINE} ${selected.has(tg.name) ? 'sel' : ''}`}>
        <div className="flex min-h-[64px] flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5">
          <span className="ss-first flex-[1_1_300px]">
            <span className="ss-lead">
              <Checkbox
                label={t('instructions.shared.select', { name: tg.name })}
                hideLabel
                checked={selected.has(tg.name)}
                disabled={Boolean(tg.same_as)}
                onChange={(v) => {
                  const next = new Set(selected);
                  if (v) next.add(tg.name);
                  else next.delete(tg.name);
                  onSelect(next);
                }}
              />
              <AgentTile target={tg.name} />
            </span>
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="flex min-w-0 flex-wrap items-baseline gap-x-2">
                {/* Not a target of its own: where it comes from is on hover, not a line on every row. */}
                {tg.rider_of ? (
                  <Tooltip content={t('instructions.hint.riderOf', { name: tg.rider_of })}>
                    <Link
                      to={`/targets/${encodeURIComponent(tg.rider_of)}?tab=instructions&tool=${encodeURIComponent(tg.name)}`}
                      className="text-[13px] font-semibold hover:underline"
                    >
                      {targetLabel(tg.name)}
                    </Link>
                  </Tooltip>
                ) : (
                  <Link
                    to={`/targets/${encodeURIComponent(tg.name)}?tab=instructions`}
                    className="text-[13px] font-semibold hover:underline"
                  >
                    {targetDisplay(tg.name)}
                  </Link>
                )}
                {/* A rider has no file of its own to show; its row names the target it reads. */}
                {tg.rider_of ? (
                  <span
                    className="min-w-0 truncate font-mono text-[12px] text-ink-3"
                    title={tg.path}
                  >
                    {shortenHome(tg.path)}
                  </span>
                ) : (
                  <button
                    type="button"
                    className="min-h-6 min-w-0 truncate text-left font-mono text-[12px] text-ink-3 hover:text-ink hover:underline"
                    title={t('instructions.peek.label', { target: tg.name })}
                    onClick={() => onPeek(tg)}
                  >
                    {shortenHome(tg.path)}
                  </button>
                )}
              </span>
              {sentence(tg).map((s) => (
                <span
                  key={s.text}
                  className={`text-[12.5px] ${s.warn ? 'text-warn' : 'text-ink-2'}`}
                >
                  {s.text}
                </span>
              ))}
            </span>
          </span>
          <span className="ml-auto flex items-center gap-3">
            {behind && (
              <Button
                variant="primary"
                size="sm"
                disabled={busy}
                aria-label={t('instructions.row.syncLabel', { target: tg.name })}
                onClick={() => onSync(tg)}
              >
                {t('extras.sync')}
              </Button>
            )}
            {on && a && (
              <>
                {/* The sentence already says what is wrong; here is what to press. */}
                {!behind && (
                  <span className={`ss-st shrink-0 ${statusTone(a.status)}`}>
                    {statusLabel(a.status, t)}
                  </span>
                )}
                <Select
                  size="sm"
                  align="end"
                  className="w-[104px] shrink-0 font-mono"
                  ariaLabel={t('instructions.mode.label', { target: tg.name, name })}
                  value={pickedMode(a.mode)}
                  disabled={busy}
                  onChange={(m) => {
                    if (m !== pickedMode(a.mode)) onMode(tg, m as InstructionsMode);
                  }}
                  options={modeOptions(tg, fileLinks).map((o) => ({
                    value: o.mode,
                    label: o.mode,
                    note: o.isDefault ? t('instructions.mode.default') : undefined,
                    disabled: Boolean(o.blocked),
                    description: modeText(o, tg),
                  }))}
                />
              </>
            )}
            <Switch
              checked={on}
              aria-label={label}
              title={label}
              disabled={busy || Boolean(tg.same_as)}
              onChange={() => onToggle(tg)}
            />
          </span>
        </div>
        {held[tg.name] && (
          <div className="ss-note bad mx-4 mb-3" role="alert">
            <TriangleAlert size={16} />
            <span className="flex-1">{held[tg.name]}</span>
          </div>
        )}
        {on && a?.status === 'modified' && (
          <div className="ss-note warn mx-4 mb-3 flex-wrap !items-center">
            <TriangleAlert size={16} className="!mt-0" />
            <span className="min-w-[200px] flex-1">
              {t(
                blockMode(a.mode) ? 'instructions.row.modifiedBlock' : 'instructions.row.modified',
                { name },
              )}
            </span>
            {(['collect', 'reapply'] as const).map((action) => (
              <Button
                key={action}
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={() => onResolve(tg, action, blockMode(a.mode))}
              >
                {t(`instructions.resolve.${action}.item${blockMode(a.mode) ? 'Block' : ''}`, {
                  name,
                })}
              </Button>
            ))}
          </div>
        )}
      </div>
    );
  };

  const grouped = targets.length > MANY;
  const stale = new Set(needsSync(targets, name).map((tg) => tg.name));
  // A target that reads another's file goes where that one is.
  const reads = (tg: SharedInstructionsTarget) =>
    (tg.same_as && targets.find((x) => x.name === tg.same_as)) || tg;
  const groupOf = (tg: SharedInstructionsTarget): Group =>
    stale.has(tg.name) ? 'stale' : isOn(reads(tg)) ? 'connected' : 'own';
  const inFront = new Set(front.map((tg) => tg.name));
  const rest = targets.filter((tg) => !inFront.has(tg.name));
  const wanted = query.trim().toLowerCase();
  const matches = (tg: SharedInstructionsTarget) => tg.name.toLowerCase().includes(wanted);
  const groups = GROUPS.map((g) => {
    const all = rest.filter((tg) => groupOf(tg) === g.id);
    const label = t(`instructions.group.${g.id}`);
    const found = !wanted || label.toLowerCase().includes(wanted) ? all : all.filter(matches);
    // Something the keeper has to see starts its group open.
    const look = all.some((tg) => Boolean(held[tg.name]) || targetTrouble(tg, file));
    return { ...g, label, rows: found, open: wanted ? true : (opened[g.id] ?? look) };
  }).filter((g) => g.rows.length > 0);
  const byName = (tg: SharedInstructionsTarget) => tg.name;

  return (
    <>
      <RevealList items={front} keyOf={byName}>
        {row}
      </RevealList>
      {frontRows}
      <Reveal open={open} still>
        <div className={`ss-r flex-wrap !gap-y-2 !py-2.5 ${LINE}`}>
          {tools.select}
          {grouped ? (
            <label className="ss-inp h-[34px] min-w-0 flex-[1_1_200px]">
              <Search size={15} className="shrink-0 text-ink-3" />
              <input
                type="search"
                value={query}
                onChange={(e) => {
                  setMoves(false);
                  setQuery(e.target.value);
                }}
                placeholder={t('instructions.search.targets')}
                aria-label={t('instructions.search.targets')}
              />
            </label>
          ) : (
            <h3 className="min-w-0 flex-1 text-[13px] font-semibold">
              {t('instructions.detail.targets')}
            </h3>
          )}
          <span className="ml-auto flex shrink-0 items-center gap-1">{tools.actions}</span>
        </div>
        {!grouped ? (
          <RevealList items={rest} keyOf={byName}>
            {row}
          </RevealList>
        ) : (
          <>
            {/* A target already shown above is not missing. */}
            {groups.length === 0 && !front.some(matches) && (
              <div className={`ss-r text-[13px] text-ink-3 ${LINE}`}>
                {t('instructions.search.none')}
              </div>
            )}
            <RevealList items={groups} keyOf={(g) => g.id} still={Boolean(wanted)}>
              {(g) => (
                <>
                  <div
                    className={`group ss-r !min-h-11 !py-1.5 ${LINE} ${wanted ? '' : 'link'} ${moves ? 'transition-colors duration-200' : ''} ${g.open ? 'bg-sunken' : ''}`}
                  >
                    <button
                      type="button"
                      aria-expanded={g.open}
                      disabled={Boolean(wanted)}
                      className="flex min-h-7 min-w-0 flex-1 items-center gap-2.5 text-start text-[13px] after:absolute after:inset-0"
                      onClick={() => {
                        setMoves(true);
                        setOpened((prev) => ({ ...prev, [g.id]: !g.open }));
                      }}
                    >
                      <ChevronRight
                        size={15}
                        className={`shrink-0 text-ink-3 ${moves ? 'transition-transform' : ''} duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${g.open ? 'rotate-90' : ''}`}
                      />
                      <span className={`ss-st ${g.tone}`}>{g.label}</span>
                      <span className="ss-cnt">{g.rows.length}</span>
                      <AgentStack
                        targets={g.rows.map(byName)}
                        max={6}
                        showRest
                        className={`ms-auto group-hover:[&>.ss-at]:shadow-[0_0_0_2px_var(--sunken)] ${moves ? 'transition-opacity duration-200' : ''} ${g.open ? 'opacity-0' : ''}`}
                        aria-hidden="true"
                      />
                    </button>
                  </div>
                  <Reveal open={g.open} className={moves ? '' : '!transition-none'}>
                    {g.open ? (
                      <RevealList items={g.rows} keyOf={byName} still={Boolean(wanted)}>
                        {row}
                      </RevealList>
                    ) : null}
                  </Reveal>
                </>
              )}
            </RevealList>
          </>
        )}
        {children}
      </Reveal>
    </>
  );
}
