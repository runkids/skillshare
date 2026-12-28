import { Check } from 'lucide-react';
import { hookAgents, type HookTargetDef } from '../../api/hooks';
import { useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { catalogEvent, eventDescription, type HookCatalog } from './hookCatalog';
import { momentEvents, momentKey, type Moment } from './hookTimeline';
import { hookLabel } from './hooksView';

/** What every command target calls one moment of a conversation, side by side. */
export default function HooksMomentDialog({
  moment,
  catalog,
  targets,
  onClose,
}: {
  moment: Moment;
  catalog: HookCatalog;
  targets: HookTargetDef[];
  onClose: () => void;
}) {
  const t = useT();
  const title = t(momentKey(moment));
  // Accounts of one target share its events, so each target is listed once.
  const known = new Set(targets.filter((x) => x.kind === 'command').map((x) => x.agent ?? x.name));
  const agents = hookAgents.filter((a) => known.has(a) && catalog[a]);
  return (
    <DialogShell open onClose={onClose} padding="none" ariaLabel={title} className="!max-w-[760px]">
      <DialogHeader
        title={title}
        subtitle={t(`hooks.timeline.when.${moment.toLowerCase()}`)}
        onClose={onClose}
      />
      <div className="db">
        <div className="ss-tbl ss-tl-compare">
          <table>
            <thead>
              <tr>
                <th>{t('hooks.timeline.compare.target')}</th>
                <th>{t('hooks.timeline.compare.event')}</th>
                <th>{t('hooks.timeline.compare.matcher')}</th>
                <th>{t('hooks.timeline.compare.says')}</th>
              </tr>
            </thead>
            <tbody>
              {agents.map((agent) => {
                const events = momentEvents(catalog, agent, moment);
                return (
                  <tr key={agent} className={events.length ? '' : 'none'}>
                    <th>
                      <span className="flex items-center gap-2">
                        <AgentIcon target={agent} size={15} />
                        {hookLabel(agent)}
                      </span>
                    </th>
                    {events.length === 0 ? (
                      <td colSpan={3}>{t('hooks.timeline.noMoment')}</td>
                    ) : (
                      <>
                        <td>
                          {events.map((name) => (
                            <code key={name}>{name}</code>
                          ))}
                        </td>
                        <td>
                          {events.map((name) => (
                            <span key={name} className="cell">
                              {catalogEvent(catalog, agent, name)?.matcher && (
                                <Check size={14} aria-label={t('hooks.timeline.compare.matcher')} />
                              )}
                            </span>
                          ))}
                        </td>
                        <td>
                          {events.map((name) => (
                            <span key={name} className="cell">
                              {eventDescription(
                                t,
                                agent,
                                name,
                                catalogEvent(catalog, agent, name)?.description ?? '',
                              )}
                            </span>
                          ))}
                        </td>
                      </>
                    )}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
      </div>
    </DialogShell>
  );
}
