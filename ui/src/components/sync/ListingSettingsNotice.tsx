import { AlertCircle } from 'lucide-react';
import type { ListingSettings } from '../../api/client';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';
import SyncError from './SyncError';
import { listingRows } from './syncView';

interface Props {
  settings?: ListingSettings;
  /** Why a key could not be read or written; the rest of the sync went ahead. */
  error?: string;
}

/** The Agent settings a sync changed (or would change) for the skill listing limit, and the failure when it could not write one. */
export default function ListingSettingsNotice({ settings, error }: Props) {
  const t = useT();
  const rows = listingRows(settings);
  if (rows.length === 0 && !error) return null;
  return (
    <>
      {error && (
        <div className="ss-note bad" role="alert">
          <AlertCircle size={16} />
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <b>{t('sync.listing.failedTitle')}</b>
            <span>{t('sync.listing.failedWhy')}</span>
            <SyncError error={error} />
          </div>
        </div>
      )}
      {rows.length > 0 && (
        <section className="flex flex-col gap-3" aria-labelledby="sync-listing-title">
          <div className="flex items-center gap-2">
            <h2 id="sync-listing-title" className="text-[15px] font-semibold">
              {t('sync.listing.title')}
            </h2>
            <span className="text-xs text-ink-3">{t('sync.listing.caption')}</span>
          </div>
          <div className="ss-list">
            {rows.map((c) => (
              <div key={`${c.file}/${c.key}`} className="ss-r !items-start text-[13px]">
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="flex flex-wrap items-center gap-x-3 gap-y-1 font-semibold">
                    {c.targets.map((name) => (
                      <span key={name} className="inline-flex items-center gap-1.5">
                        <AgentTile target={name} size="sm" />
                        {name}
                      </span>
                    ))}
                  </span>
                  <span className="break-all font-mono text-xs text-ink-3">
                    {c.key} · {shortenHome(c.file)}
                  </span>
                </div>
                <span className="shrink-0 pt-px font-mono text-[13px]">
                  {c.action === 'remove' ? (
                    <span className="line-through">{c.current}</span>
                  ) : (
                    `${c.current ?? t('sync.listing.unset')} → ${c.value}`
                  )}
                </span>
                <span
                  className={`inline-flex w-24 shrink-0 items-center gap-1.5 pt-px ${settings?.applied ? 'text-ink-2' : 'text-link'}`}
                >
                  <span
                    aria-hidden="true"
                    className={`size-[7px] shrink-0 rounded-full bg-current ${settings?.applied ? 'text-ok' : ''}`}
                  />
                  {t(`sync.listing.${settings?.applied ? 'done' : 'will'}.${c.action}`)}
                </span>
              </div>
            ))}
          </div>
        </section>
      )}
    </>
  );
}
