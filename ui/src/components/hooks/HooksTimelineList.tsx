import { Ban } from 'lucide-react';
import { plural, useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import type { TimelineProps } from './HooksTimeline';
import {
  MOMENTS,
  momentKey,
  whenKey,
  type Timeline,
  type TimelineEvent,
  type TimelineLane,
} from './hookTimeline';
import { keyLabel } from './hooksView';

/** The timeline on a narrow screen: the moments from top to bottom, and each target's hooks under them. */
export default function HooksTimelineList({
  accounts,
  onEdit,
  timeline,
}: TimelineProps & { timeline: Timeline }) {
  const t = useT();
  const label = (key: string) => keyLabel(accounts, key);
  const chip = (p: { name: string; off: boolean; broken: boolean }) => (
    <button
      key={p.name}
      type="button"
      className={`ss-tl-hk ${p.off ? 'off' : ''}`}
      aria-label={
        p.off
          ? `${p.name} (${t(p.broken ? 'hooks.fix.needed' : 'hooks.timeline.cell.off')})`
          : undefined
      }
      onClick={() => onEdit(p.name)}
    >
      {p.off && <Ban size={11} />}
      <span>{p.name}</span>
    </button>
  );
  /* A target's row at one point: each of its events there that has a hook, under its own name. */
  const row = (lane: TimelineLane, events: TimelineEvent[] | null) => {
    const held = events?.filter((e) => e.pills.length > 0) ?? [];
    const lines = held.length > 0 ? held : (events?.slice(0, 1) ?? []);
    return (
      <div key={lane.key} className="ss-r row">
        <AgentIcon target={lane.agent} size={16} />
        <span className="who">
          <b>{label(lane.key)}</b>
          {!events && <small>{t('hooks.timeline.noMoment')}</small>}
          {lines.map((e) => (
            <span key={e.name} className="ev">
              <code>{e.name}</code>
              <span className="hk">
                {e.pills.map((p) =>
                  chip({ name: p.name, off: p.off || p.broken, broken: p.broken }),
                )}
              </span>
            </span>
          ))}
        </span>
      </div>
    );
  };
  const sections = [
    ...MOMENTS.map((m, c) => ({
      id: m as string,
      title: t(momentKey(m)),
      when: t(whenKey(m)),
      rows: timeline.lanes.map((lane) => row(lane, lane.cells[c])),
    })),
    {
      id: 'other',
      title: t('hooks.timeline.other'),
      when: '',
      rows: timeline.lanes.filter((l) => l.other.length > 0).map((l) => row(l, l.other)),
    },
  ].filter((s) => s.rows.length > 0);
  return (
    <div className="ss-tl-list">
      {sections.map((s) => (
        <section key={s.id}>
          <h3>{s.title}</h3>
          {s.when && <p>{s.when}</p>}
          <div className="ss-list">{s.rows}</div>
        </section>
      ))}
      {timeline.off.length > 0 && (
        <section>
          <h3>{t('hooks.timeline.offTitle')}</h3>
          <div className="ss-list">
            {timeline.off.map((lane) => (
              <div key={`${lane.kind}:${lane.key}`} className="ss-r row">
                {lane.agent && <AgentIcon target={lane.agent} size={16} />}
                <span className="who">
                  <b>
                    {lane.kind === 'none' ? t('hooks.timeline.off.noneTitle') : label(lane.key)}
                  </b>
                  <small>{t(`hooks.timeline.off.${lane.kind}`)}</small>
                  <span className="ev">
                    <span className="hk">{lane.hooks.map(chip)}</span>
                  </span>
                </span>
              </div>
            ))}
          </div>
        </section>
      )}
      {timeline.unused.length > 0 && (
        <p className="more">
          {t(plural('hooks.timeline.unused', timeline.unused.length), {
            count: timeline.unused.length,
          })}
          {': '}
          {timeline.unused.map(label).join(', ')}
        </p>
      )}
    </div>
  );
}
