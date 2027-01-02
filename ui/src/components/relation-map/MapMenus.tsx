import { useCallback, useMemo, useState, type ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { ArrowRight, Check, Folder, Search } from 'lucide-react';
import { plural, useI18n, useT } from '../../i18n';
import { splitStack } from '../../lib/splitStack';
import AgentIcon from '../AgentIcon';
import { joinList, previewReason } from '../targets/targetView';
import { canToggle, setMode, setSkills, toggle, withSharers } from './mapDraft';
import { KIND_LABEL, doorOf } from './mapLabels';
import type { Anchor } from './mapLayout';
import {
  NO_DRAFT,
  entryOf,
  fate,
  isEditable,
  isFiltered,
  missing,
  modeOf,
  readsOf,
  skillsOn,
  spread,
  taken,
  unevenSkills,
  type Dest,
  type Draft,
  type Item,
  type Kind,
  type RelationMap,
  type Uneven,
} from './mapModel';

/** The floating panel a card or label opens, anchored in the map's box. */
export function Panel({
  at,
  label,
  width,
  children,
}: {
  at: Anchor;
  label: string;
  width: number;
  children: ReactNode;
}) {
  // The keyboard follows into the menu; Esc brings it back to what opened it.
  const focusIn = useCallback((el: HTMLDivElement | null) => {
    el?.querySelector<HTMLElement>('input, button:not(:disabled), a')?.focus({
      preventScroll: true,
    });
  }, []);
  return (
    <div
      ref={focusIn}
      data-still
      role="group"
      aria-label={label}
      className={`ss-map-menu ${at.bottom === undefined ? '' : 'up'}`}
      style={{ left: at.x, top: at.top, bottom: at.bottom, width, maxHeight: at.room }}
    >
      {children}
    </div>
  );
}

/** Rows the search shows at once; typing narrows a longer list. */
const FOUND = 100;
/** Logos a row shows before it counts the rest. */
const WHO = 3;

/** Who has a skill, or who does not, whichever are fewer. */
function Who({ only, who, of }: Uneven) {
  const { t, locale } = useI18n();
  if (who.length === 0) return <small>{`0 / ${of}`}</small>;
  const { shown, rest } = splitStack(who, WHO, true);
  const say = t(only ? 'relationMap.find.only' : 'relationMap.find.not');
  const names = joinList(
    who.map((d) => d.name),
    locale,
  );
  return (
    <small className="flex items-center gap-2" title={`${say} ${names}`}>
      {say}
      <span className="sr-only">{names}</span>
      <span className="flex items-center gap-1" aria-hidden="true">
        {shown.map((d) =>
          d.type === 'project' ? (
            <Folder key={d.id} size={14} />
          ) : (
            <AgentIcon key={d.id} target={d.id} size={14} />
          ),
        )}
        {rest > 0 && `+${rest}`}
      </span>
    </small>
  );
}

export function FindMenu({
  at,
  map,
  kind,
  one,
  draft,
  narrow,
  onNarrow,
  onFind,
}: {
  at: Anchor;
  map: RelationMap;
  kind: Kind;
  /** The one that is shown on the map, while the menu stays open. */
  one: string | null;
  draft: Draft;
  /** Whether only the skills that not every destination has are listed. */
  narrow: boolean;
  onNarrow: (next: boolean) => void;
  /** `stay` keeps the menu open, to go through a narrowed list one by one. */
  onFind: (key: string, stay: boolean) => void;
}) {
  const t = useT();
  const [query, setQuery] = useState('');
  const q = query.trim().toLowerCase();
  const uneven = useMemo(
    () => (kind === 'skill' ? unevenSkills(map, draft) : []),
    [map, kind, draft],
  );
  const narrowed = narrow && uneven.length > 0;
  const all: (Uneven | { item: Item })[] = narrowed
    ? uneven
    : map.items[kind].map((item) => ({ item }));
  const found = all.filter(({ item }) => item.name.toLowerCase().includes(q));
  const reach = (key: string) => {
    const { to, of } = spread(map, kind, key, draft);
    return isFiltered(kind) || kind === 'mcp' ? `${to} / ${of}` : to;
  };
  const label = t('relationMap.find.label', { kind: KIND_LABEL[kind] });
  return (
    <Panel at={at} label={label} width={300}>
      <div className="find">
        <Search size={15} />
        <input
          type="text"
          value={query}
          aria-label={label}
          placeholder={label}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.nativeEvent.isComposing && found[0]) {
              e.preventDefault();
              onFind(found[0].item.key, narrowed);
            }
          }}
        />
        {!narrowed && <span>{t('relationMap.find.head')}</span>}
      </div>
      {/* When every destination has every skill there is nothing to narrow to. */}
      {uneven.length > 0 && (
        <button
          type="button"
          role="checkbox"
          aria-checked={narrowed}
          className="narrow"
          onClick={() => onNarrow(!narrowed)}
        >
          <span className={`ss-chk ${narrowed ? 'on' : ''}`} aria-hidden="true">
            {narrowed && <Check size={12} strokeWidth={3} />}
          </span>
          <span className="grow">{t('relationMap.find.uneven')}</span>
          <small>{t(plural('relationMap.items', uneven.length), { count: uneven.length })}</small>
        </button>
      )}
      <div className="scroll found">
        {found.slice(0, FOUND).map((row) => {
          const { item } = row;
          return (
            <button
              key={item.key}
              type="button"
              aria-pressed={narrowed ? item.key === one : undefined}
              onClick={() => onFind(item.key, narrowed)}
            >
              <span className="grow truncate" title={item.name}>
                {item.name}
              </span>
              {'who' in row ? <Who {...row} /> : <small>{reach(item.key)}</small>}
            </button>
          );
        })}
        {found.length === 0 && <p>{t('relationMap.find.none')}</p>}
        {found.length > FOUND && (
          <p>{t('relationMap.find.more', { count: found.length - FOUND })}</p>
        )}
      </div>
    </Panel>
  );
}

/** The repositories things came from. */
export function RepoMenu({ at, repos }: { at: Anchor; repos: { name: string; count: number }[] }) {
  const t = useT();
  return (
    <Panel at={at} label={t('relationMap.from.list')} width={272}>
      <p>{t('relationMap.from.text')}</p>
      <div className="scroll">
        {repos.map((repo) => (
          <div key={repo.name} className="row">
            <span className="grow truncate" title={repo.name}>
              {repo.name}
            </span>
            <small>{t(plural('relationMap.items', repo.count), { count: repo.count })}</small>
          </div>
        ))}
      </div>
    </Panel>
  );
}

export function GroupMenu({
  at,
  dests,
  apart,
  onPick,
}: {
  at: Anchor;
  dests: Dest[];
  apart: Dest[];
  onPick: (dest: Dest) => void;
}) {
  const t = useT();
  return (
    <Panel at={at} label={t('relationMap.single.open')} width={288}>
      <p>{t('relationMap.single.text', { count: dests.length })}</p>
      <div className="scroll two">
        {dests.map((dest) => (
          <button key={dest.id} type="button" onClick={() => onPick(dest)}>
            <AgentIcon target={dest.id} size={16} />
            <span className="grow truncate">{dest.name}</span>
            {apart.includes(dest) && (
              <small className="!text-link">{t('relationMap.single.edited')}</small>
            )}
          </button>
        ))}
      </div>
    </Panel>
  );
}

const MODES = ['merge', 'copy', 'symlink'] as const;

export function LineMenu({
  at,
  map,
  view,
  kind,
  who,
  where,
  one,
  draft,
  onDraft,
  onFind,
  onClose,
}: {
  at: Anchor;
  map: RelationMap;
  view: RelationMap;
  kind: Kind;
  /** The targets the card stands for. */
  who: Dest[];
  where: string;
  /** The skill, server or other thing picked from this kind. */
  one: string | null;
  draft: Draft;
  onDraft: (next: Draft) => void;
  onFind: (key: string) => void;
  onClose: () => void;
}) {
  const { t, locale } = useI18n();
  const dest = who[0];
  const target = dest.targets[0];
  const editable = isEditable(dest);
  // Targets that write one folder change together, or each sync would undo the other.
  const all = kind === 'skill' ? withSharers(map, who) : who;
  const sharers = all.filter((d) => !who.includes(d));
  const name = (key: string) => map.items[kind].find((i) => i.key === key)?.name ?? key;
  const title = t('relationMap.line', { what: one ? name(one) : KIND_LABEL[kind], where });
  const notes: string[] = [];
  const doorTo = doorOf(kind, dest);
  let door = true;
  let body: ReactNode = null;

  const change = (next: Draft) => {
    onDraft(next);
    onClose();
  };

  if (one) {
    const f = fate(map, dest, kind, one, draft);
    const entry = isFiltered(kind) ? entryOf(map, dest, kind, one, draft) : undefined;
    notes.push(
      f.why === 'all'
        ? t('relationMap.menu.linksAll')
        : f.why === 'off'
          ? t('targets.skillsOff')
          : f.on || !entry
            ? map.placed[kind as 'extra']?.get(dest.id)?.get(one) ||
              t('relationMap.label.connected')
            : previewReason(t, entry, true),
    );
    if (f.why === 'miss' && canToggle(map, all, kind, one, draft))
      body = (
        <>
          <hr />
          <button type="button" onClick={() => change(toggle(draft, map, all, kind, one, true))}>
            {t('relationMap.menu.include')}
          </button>
        </>
      );
  } else if (isFiltered(kind)) {
    const on = kind === 'agent' || skillsOn(dest, draft);
    const mode = modeOf(dest, kind, draft);
    const include = kind === 'skill' ? target.include : (target.agentInclude ?? []);
    const exclude = kind === 'skill' ? target.exclude : (target.agentExclude ?? []);
    const filters = [
      include.length > 0 && `include: ${include.join(', ')}`,
      exclude.length > 0 && `exclude: ${exclude.join(', ')}`,
    ].filter(Boolean);
    notes.push(
      on ? filters.join(' · ') || t('relationMap.menu.everything') : t('relationMap.menu.off'),
    );
    const gone = on && mode !== 'symlink' ? missing(view, dest, kind, draft) : [];
    // What the filters leave out also goes there in symlink mode.
    const filtered = missing(map, dest, kind, on && mode !== 'symlink' ? draft : NO_DRAFT).length;
    door = !(kind === 'skill' && editable);
    body = (
      <>
        {kind === 'skill' &&
          editable &&
          MODES.map((m) => (
            <button
              key={m}
              type="button"
              className="mode"
              aria-pressed={on && mode === m}
              onClick={() => change(setMode(draft, all, m))}
            >
              <span className="grow">
                <b>{m}</b>
                <span>
                  {m === 'symlink' && target.skillsEnabled !== false && filtered > 0
                    ? t('relationMap.mode.symlinkAll', { count: filtered })
                    : t(`relationMap.mode.${m}`)}
                </span>
              </span>
              {on && mode === m && <Check size={15} />}
            </button>
          ))}
        {gone.length > 0 && (
          <>
            <hr />
            <p>{t(plural('relationMap.menu.missing', gone.length), { count: gone.length })}</p>
            <div className="scroll short">
              {gone.map((item) => (
                <button key={item.key} type="button" onClick={() => onFind(item.key)}>
                  <span className="truncate" title={item.name}>
                    {item.name}
                  </span>
                </button>
              ))}
            </div>
          </>
        )}
        {kind === 'skill' && editable && (
          <>
            <hr />
            <button type="button" onClick={() => change(setSkills(draft, all, !on))}>
              {t(on ? 'targetDetail.skillsOff.stop' : 'targetDetail.skillsOff.resume')}
            </button>
          </>
        )}
      </>
    );
  } else if (kind === 'mcp' && dest.mcp) {
    notes.push(t('relationMap.menu.mcp'));
    body = (
      <div className="scroll">
        {map.items.mcp.map((item) => {
          const on = fate(map, dest, kind, item.key, draft).on;
          return (
            <button
              key={item.key}
              type="button"
              aria-pressed={on}
              disabled={!canToggle(map, who, kind, item.key, draft)}
              onClick={() => onDraft(toggle(draft, map, who, kind, item.key, !on))}
            >
              <span className="grow truncate">{item.name}</span>
              {on && <Check size={15} />}
            </button>
          );
        })}
      </div>
    );
  } else {
    notes.push(t('relationMap.menu.here'));
    body = (
      <div className="scroll">
        {taken(map, dest, kind, draft).map((item) => (
          <button key={item.key} type="button" onClick={() => onFind(item.key)}>
            <span className="grow truncate" title={item.name}>
              {item.name}
            </span>
            <small>
              {kind !== 'mcp' && map.placed[kind as 'extra'].get(dest.id)?.get(item.key)}
            </small>
          </button>
        ))}
      </div>
    );
  }
  if (kind === 'skill')
    for (const read of readsOf(view, who, draft, one ?? undefined)) {
      const text = t(plural('relationMap.menu.reads', read.items.length), {
        count: read.items.length,
        from: joinList(
          read.from.map((d) => d.name),
          locale,
        ),
        path: read.path,
      });
      const by = joinList(
        read.by.map((d) => d.name),
        locale,
      );
      notes.push(read.by.length < who.length ? `${by}: ${text}` : text);
    }
  if (editable && who.length > 1 && (kind === 'skill' || kind === 'agent' || kind === 'mcp'))
    notes.push(t('relationMap.menu.together', { count: who.length }));
  if (editable && sharers.length > 0)
    notes.push(
      t('relationMap.menu.shared', {
        names: joinList(
          [dest, ...sharers].map((d) => d.name),
          locale,
        ),
      }),
    );

  return (
    <Panel at={at} label={title} width={272}>
      <div className="head">
        <b>{title}</b>
        {notes.map((note) => (
          <span key={note}>{note}</span>
        ))}
      </div>
      {body}
      {door && (
        <Link to={doorTo.to}>
          <span className="grow">
            {t('relationMap.door', {
              page: doorTo.translate ? t(doorTo.page) : doorTo.page,
            })}
          </span>
          <ArrowRight size={14} />
        </Link>
      )}
    </Panel>
  );
}
