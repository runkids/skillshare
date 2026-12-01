import AgentIcon from '../AgentIcon';
import { useT } from '../../i18n';
import type { SectionGroup } from './serverSections';

interface Props {
  groups: SectionGroup[];
  active: string;
  onPick: (id: string) => void;
}

/** The server dialog's sections, each with what it holds now, so nothing has to be opened to be seen. */
export default function SectionNav({ groups, active, onPick }: Props) {
  const t = useT();
  return (
    <nav className="ss-secnav" aria-label={t('mcp.nav.label')}>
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
                item.done && <i className="ok" role="img" aria-label={t('mcp.nav.done')} />
              )}
            </button>
          ))}
        </div>
      ))}
    </nav>
  );
}
