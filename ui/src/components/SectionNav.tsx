import AgentIcon from './AgentIcon';
import { useT } from '../i18n';

/** One entry in a dialog's section list: what it is and what it holds right now. */
export interface SectionItem {
  id: string;
  label: string;
  summary: string;
  /** The section holds something that stops the save. */
  bad?: boolean;
  /** The section holds all it needs. */
  done?: boolean;
  /** The Agent the section is about, shown by its icon. */
  agent?: string;
}

export interface SectionGroup {
  label: string;
  items: SectionItem[];
}

interface Props {
  /** Names the list for screen readers. */
  label: string;
  groups: SectionGroup[];
  active: string;
  onPick: (id: string) => void;
}

/** A dialog's sections, each with what it holds now, so nothing has to be opened to be seen. */
export default function SectionNav({ label, groups, active, onPick }: Props) {
  const t = useT();
  return (
    <nav className="ss-secnav" aria-label={label}>
      {groups.map((group) => (
        <div key={group.label} className="grp">
          <span className="g">{group.label}</span>
          {group.items.map((item) => (
            <button
              key={item.id}
              type="button"
              className={item.id === active ? 'on' : ''}
              aria-current={item.id === active ? 'true' : undefined}
              onClick={() => onPick(item.id)}
            >
              {item.agent && (
                <span className="ic">
                  <AgentIcon target={item.agent} size={14} />
                </span>
              )}
              <span className="flex min-w-0 flex-1 flex-col">
                <b>{item.label}</b>
                <small className={item.bad ? 'bad' : undefined}>{item.summary}</small>
              </span>
              {item.bad ? (
                <i className="bad" aria-hidden="true" />
              ) : (
                item.done && <i className="ok" role="img" aria-label={t('common.filledIn')} />
              )}
            </button>
          ))}
        </div>
      ))}
    </nav>
  );
}
