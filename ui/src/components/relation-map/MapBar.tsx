import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { ArrowRight, Check, RefreshCw, TriangleAlert, X } from 'lucide-react';
import { plural, useT } from '../../i18n';
import { formatTrackedRepoName } from '../../lib/resourceNames';
import AgentStack from '../AgentStack';
import Button from '../Button';
import IconButton from '../IconButton';
import Reveal from '../Reveal';
import Spinner from '../Spinner';
import SyncError from '../sync/SyncError';
import { Glyph, Tally } from '../sync/SyncMarks';
import { rowReason, tally, type SyncItem } from '../sync/syncView';
import type { ConfigLine } from './mapDraft';
import { KIND_LABEL } from './mapLabels';
import type { RelationMap } from './mapModel';
import { destsOf, type Blocked } from './useMapSync';

/** Same changes to the same targets fold into one row past this many. */
const FOLD = 3;
const ORDER = ['conflict', 'add', 'adopt', 'update', 'remove', 'kept'];

interface Row {
  key: string;
  item: SyncItem;
  more: number;
}

/** One row per change, or one for all the changes that read the same. */
function foldRows(items: SyncItem[]): Row[] {
  const same = new Map<string, SyncItem[]>();
  for (const item of items) {
    const { row, group, targets } = item;
    const key = [
      row.part,
      row.icon,
      row.text,
      row.detail,
      group.part === 'target' ? targets.join() : group.key,
    ].join('\t');
    same.set(key, [...(same.get(key) ?? []), item]);
  }
  return [...same]
    .flatMap(([key, list]) =>
      list.length > FOLD
        ? [{ key, item: list[0], more: list.length }]
        : list.map((item) => ({ key: item.key, item, more: 0 })),
    )
    .sort((a, b) => ORDER.indexOf(a.item.row.icon) - ORDER.indexOf(b.item.row.icon));
}

function ConfigLines({ lines }: { lines: ConfigLine[] }) {
  return (
    <div className="lines">
      {lines.map((line, i) => (
        <div key={i}>
          <div>{line.at}</div>
          {line.was && <del>{line.was}</del>}
          {line.now && <ins>{line.now}</ins>}
        </div>
      ))}
    </div>
  );
}

function SyncRows({
  map,
  items,
  picked,
  onShow,
}: {
  map: RelationMap;
  items: SyncItem[];
  picked: string | null;
  onShow: (item: SyncItem, folded: boolean) => void;
}) {
  const t = useT();
  return (
    <div className="rows">
      {foldRows(items).map(({ key, item, more }) => {
        const { row } = item;
        const dests = destsOf(map, item).map((id) => map.byId.get(id)!);
        const name =
          row.part === 'extra' && row.name !== item.group.name
            ? `${item.group.name} / ${row.name}`
            : row.part === 'skill'
              ? (map.items.skill.find((s) => s.key === row.name)?.name ??
                formatTrackedRepoName(row.name.replace(/__/g, '/')))
              : row.name;
        const why = rowReason(t, row);
        return (
          <button
            key={key}
            type="button"
            aria-pressed={!more && picked === `${row.part}\t${row.name}`}
            onClick={() => onShow(item, more > 0)}
          >
            <Glyph icon={row.icon} />
            <b className="truncate" title={name}>
              {more
                ? `${KIND_LABEL[row.part]} · ${t(plural('relationMap.items', more), { count: more })}`
                : name}
            </b>
            <span className="grow truncate" title={why}>
              {why}
            </span>
            <AgentStack
              targets={dests.filter((d) => d.type !== 'project').map((d) => d.id)}
              max={5}
              iconSize={13}
            />
            <span className="shrink-0">
              {dests.length > 1
                ? t('relationMap.targets.other', { count: dests.length })
                : dests[0]?.name}
            </span>
          </button>
        );
      })}
      <Link to="/sync">
        {t('relationMap.bar.toSync')}
        <ArrowRight size={13} />
      </Link>
    </div>
  );
}

export interface MapBarProps {
  map: RelationMap;
  /** Changes not saved yet. */
  changes: number;
  lines: ConfigLine[];
  warnings: string[];
  /** What saving removes is still being looked up. */
  checkingOff: boolean;
  blocked: Blocked[];
  busy: '' | 'saving' | 'checking' | 'syncing';
  /** What a sync would do with what is saved. */
  items: SyncItem[];
  pending: number;
  /** Shown for a moment after a sync. */
  note: string;
  error: string;
  onClearError: () => void;
  open: boolean;
  onOpen: (open: boolean) => void;
  picked: string | null;
  onShow: (item: SyncItem, folded: boolean) => void;
  onSave: () => void;
  onDiscard: () => void;
  onSync: () => void;
}

/** One bar for what is not saved, then for what is not synced. Its list opens upwards. */
export default function MapBar(props: MapBarProps) {
  const { map, changes, lines, warnings, busy, items, pending, note, error, open } = props;
  const t = useT();
  const checking = busy === 'checking';
  const dirty = changes > 0 && !checking;
  const late = !dirty && !checking && pending > 0;
  const saved = !dirty && !checking && !late && !!note;
  const blocked = dirty || checking ? [] : props.blocked;
  if (!dirty && !checking && !late && !saved && !error && blocked.length === 0) return null;

  const more = (label: string) => (
    <button
      type="button"
      className="ss-btn ghost sm me-auto"
      aria-expanded={open}
      onClick={() => props.onOpen(!open)}
    >
      {open ? t('relationMap.bar.collapse') : label}
    </button>
  );
  let line: ReactNode = null;
  if (dirty)
    line = (
      <>
        <span>{t(plural('relationMap.bar.unsaved', changes), { count: changes })}</span>
        {more(t('relationMap.bar.seeDiff'))}
        <Button variant="secondary" onClick={props.onDiscard} disabled={!!busy}>
          {t('config.discard.confirmText')}
        </Button>
        <Button onClick={props.onSave} loading={busy === 'saving'} disabled={props.checkingOff}>
          {t('common.save')}
        </Button>
      </>
    );
  else if (checking)
    line = (
      <>
        <Spinner size="sm" />
        <span className="!text-ink-2">{t('relationMap.bar.checking')}</span>
      </>
    );
  else if (late)
    line = (
      <>
        <span>{t('relationMap.bar.after')}</span>
        <span className="whitespace-pre">
          <Tally marks={tally(items.map((i) => i.row))} />
        </span>
        {more(t('relationMap.bar.seeList'))}
        <Button onClick={props.onSync} loading={busy === 'syncing'}>
          {busy !== 'syncing' && <RefreshCw size={15} />}
          {t('layout.nav.sync')}
        </Button>
      </>
    );
  else if (saved)
    line = (
      <>
        <Check size={15} className="text-ok" />
        <span>{note}</span>
      </>
    );

  return (
    <div className="ss-map-bar" role="status" data-still>
      <Reveal open={open && (dirty || late)}>
        <div className="list">
          {dirty ? (
            <ConfigLines lines={lines} />
          ) : (
            <SyncRows map={map} items={items} picked={props.picked} onShow={props.onShow} />
          )}
        </div>
      </Reveal>
      {error && (
        <div className="say bad">
          <TriangleAlert size={15} />
          <span className="flex-1">{error}</span>
          <IconButton
            size="sm"
            icon={<X size={14} />}
            label={t('common.close')}
            onClick={props.onClearError}
          />
        </div>
      )}
      {dirty &&
        warnings.map((text) => (
          <div key={text} className="say">
            <TriangleAlert size={15} />
            <span>{text}</span>
          </div>
        ))}
      {blocked.map(({ part, error: why }) => (
        <div key={part} className="say">
          <TriangleAlert size={15} />
          <div className="min-w-0 flex-1">
            {why ? (
              <SyncError error={why} />
            ) : (
              t(part === 'mcp' ? 'sync.mcpBlocked' : 'sync.hooksBlocked')
            )}
          </div>
          <Link to={part === 'mcp' ? '/mcp' : '/hooks'} className="ss-btn sm shrink-0">
            {t(part === 'mcp' ? 'sync.openMcp' : 'sync.openHooks')}
          </Link>
        </div>
      ))}
      {line && <div className="line">{line}</div>}
    </div>
  );
}
