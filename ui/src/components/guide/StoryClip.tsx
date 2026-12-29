import { useMemo, type CSSProperties, type ReactNode } from 'react';
import { Check } from 'lucide-react';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { Box } from '../plugins/PluginPicture';
import { BigFolder, Flyer, Hand, Line, Thing, World } from './Stage';
import {
  layOut,
  type Holder,
  type Item,
  type Row,
  type Says,
  type Sheet,
  type Story,
} from './story';

const during = (step: number, from = 0, until = Infinity) => step >= from && step < until;
const after = (on: boolean, wait = 0) => ({ '--d': `${on ? wait : 0}s` }) as CSSProperties;

function Words({ says, step }: { says: Says; step: number }) {
  const t = useT();
  const on = during(step, says.from, says.until);
  const Icon = says.icon;
  return (
    <span
      className={`says ${says.tone ?? ''} ${says.words ? 'words' : ''} ${on ? 'on' : ''}`}
      style={{ ...after(on, says.wait), paddingLeft: (says.indent ?? 0) * 20 || undefined }}
    >
      {says.tool && <AgentTile target={says.tool} size="md" />}
      {Icon && <Icon size={16} />}
      <span className={`n ${says.typed ? 'typed' : ''}`}>{t(says.text)}</span>
      {says.end && <span className={`end ${says.endTone ?? ''}`}>{t(says.end)}</span>}
    </span>
  );
}

function SheetRow({ row, step }: { row: Row; step: number }) {
  const t = useT();
  const { control, says, lit } = row;
  const turns = [control?.press, ...(control?.turns ?? [])].filter((at) => at && step >= at);
  const on = control && !!control.on !== (turns.length % 2 === 1);
  return (
    <div className={`row ${lit?.includes(step) ? 'lit' : ''}`}>
      {(control?.kind === 'tick' || control?.kind === 'radio') && (
        <i className={`${control.kind} ${on ? 'on' : ''}`}>
          {control.kind === 'tick' && <Check size={13} />}
        </i>
      )}
      <span className="stack">
        {says.map((one) => (
          <Words key={`${one.from ?? 0}${one.text}`} says={one} step={step} />
        ))}
      </span>
      {control?.kind === 'go' && (
        <span
          hidden={step >= (control.over ?? control.press! + 1)}
          className={`go ${during(step, control.from, control.over ?? control.press! + 1) ? 'on' : ''} ${step === control.press ? 'down' : ''}`}
        >
          {t(control.label!)}
        </span>
      )}
      {control?.kind === 'switch' && (
        <span className={`ss-sw ${on ? 'on' : ''}`}>
          <i />
        </span>
      )}
    </div>
  );
}

function SheetCard({ item, step }: { item: Sheet; step: number }) {
  const t = useT();
  const Icon = item.icon;
  return (
    <div
      className={`ss-paper-card ${item.dark ? 'dark' : ''} ${item.lit?.includes(step) ? 'lit' : ''} ${item.rows.length ? '' : 'bare'}`}
      style={{ width: item.w }}
    >
      <div className="head">
        {item.tool && <AgentTile target={item.tool} size="md" />}
        {Icon && <Icon size={17} />}
        <b>{t(item.name)}</b>
        {item.end && <small>{t(item.end)}</small>}
      </div>
      {item.rows.length > 0 && (
        <div className="rows">
          {item.rows.map((row, i) => (
            // eslint-disable-next-line react/no-array-index-key -- rows never move
            <SheetRow key={i} row={row} step={step} />
          ))}
        </div>
      )}
    </div>
  );
}

function Cards({ item, step }: { item: Holder; step: number }) {
  const t = useT();
  const cards = item.rows.map((row, i) => {
    const now = row.says.find((one) => during(step, one.from, one.until));
    return (
      // eslint-disable-next-line react/no-array-index-key -- rows never move
      <div key={i} className="slot">
        <div className={`ss-paper-card ${now ? 'on' : ''}`} style={after(!!now, now?.wait)}>
          <SheetRow row={row} step={step} />
        </div>
      </div>
    );
  });
  const { inner, tools = [] } = item;
  const Icon = item.icon;
  return (
    <div
      className={`ss-holder ${item.faded !== undefined && step >= item.faded ? 'faded' : ''}`}
      style={{ width: item.w }}
    >
      {inner && (
        <div className={`inner ${during(step, inner.from) ? 'on' : ''}`}>
          <b>{t(inner.name)}</b>
          {cards.slice(0, inner.rows)}
        </div>
      )}
      {cards.slice(inner?.rows ?? 0)}
      <div className="front">
        {Icon && <Icon size={18} />}
        <b>{t(item.name)}</b>
        {item.end && <small>{t(item.end)}</small>}
        {tools.map(({ id, from }) => (
          <span key={id} className={`tool ${during(step, from) ? 'on' : ''}`}>
            <AgentTile target={id} />
          </span>
        ))}
      </div>
      {item.ticked !== undefined && (
        <i className={`done ${step >= item.ticked ? 'on' : ''}`}>
          <Check size={18} />
        </i>
      )}
    </div>
  );
}

function Drawn({ item, step }: { item: Item; step: number }): ReactNode {
  const t = useT();
  switch (item.kind) {
    case 'sheet':
      return <SheetCard item={item} step={step} />;
    case 'holder':
      return <Cards item={item} step={step} />;
    case 'folder':
      return <BigFolder open={item.open.includes(step)} name={t(item.name)} />;
    case 'button': {
      const now =
        [item, ...(item.next ?? [])].filter(({ from = 0 }) => step >= from).at(-1) ?? item;
      return (
        <div className={`ss-go ${step === now.press ? 'down' : ''}`}>
          {now.icon && <now.icon size={16} />}
          {t(now.name)}
        </div>
      );
    }
    case 'box':
      return (
        <div className="ss-carton">
          <Box open={step >= item.open} out={step > item.open} />
          <b>{item.name}</b>
        </div>
      );
    case 'meter':
      return (
        <div className="ss-meter">
          <b>{t(item.name)}</b>
          <div className="bar">
            {item.parts.map(({ size, from, until, tone = '' }, i) => (
              <i
                key={i}
                className={tone}
                style={{ width: `${during(step, from, until) ? size : 0}%` }}
              />
            ))}
            {item.marks && (
              <u style={{ left: `${item.marks.filter(({ from }) => step >= from).at(-1)!.at}%` }} />
            )}
          </div>
          <span className="stack">
            {item.parts.map(
              ({ text, from }, i) =>
                text && (
                  <span
                    key={i}
                    className={
                      during(step, from, item.parts.slice(i + 1).find((p) => p.text)?.from)
                        ? 'on'
                        : ''
                    }
                  >
                    {t(text)}
                  </span>
                ),
            )}
          </span>
        </div>
      );
  }
}

/** Plays a clip that is written down as data, see `story.ts`. */
export default function StoryClip({
  story,
  step,
  tall,
}: {
  story: Story;
  step: number;
  tall: boolean;
}) {
  const t = useT();
  const { rects, frames, line, arc, middle, shot, hand } = useMemo(
    () => layOut(story, tall),
    [story, tall],
  );
  const pointer = hand(step);
  return (
    <World shot={shot(step)}>
      {frames.map(({ name, icon: Icon, rect, from }) => (
        <Thing key={name} at={[rect.x, rect.y]} on={during(step, from)} className="ss-frame">
          <div style={{ width: rect.w, height: rect.h }}>
            <b>
              {Icon && <Icon size={17} />}
              {t(name)}
            </b>
          </div>
        </Thing>
      ))}
      {story.links?.map((link) => (
        <Line
          key={`${link.from}${link.to}${link.on}`}
          d={line(link)}
          on={during(step, link.on, link.until)}
          delay={link.wait}
          dash={link.dash}
        />
      ))}
      {story.cols.flat().map((item) => (
        <Thing
          key={item.id}
          at={[rects[item.id].x, rects[item.id].y + (item.kind === 'folder' ? 8 : 0)]}
          on={during(step, item.from, item.until)}
        >
          <Drawn item={item} step={step} />
        </Thing>
      ))}
      {story.links?.map(
        (link) =>
          link.label && (
            <Thing
              key={`${link.from}${link.to}${link.label}`}
              at={middle(link)}
              on={during(step, link.on, link.until)}
              className="ss-film-pill"
            >
              {t(link.label)}
            </Thing>
          ),
      )}
      {story.flies?.map((fly) => (
        <Flyer
          key={`${fly.at}${fly.from}${fly.to}${fly.text}`}
          path={arc(fly)}
          go={step === fly.at}
          delay={fly.wait}
        >
          {fly.icon && <fly.icon size={16} />}
          {t(fly.text)}
        </Flyer>
      ))}
      {pointer && <Hand {...pointer} />}
    </World>
  );
}
