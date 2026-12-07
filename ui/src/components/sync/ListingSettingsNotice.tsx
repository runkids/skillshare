import { AlertCircle, SlidersHorizontal } from 'lucide-react';
import type { ListingChange, ListingSettings } from '../../api/client';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';
import SyncError from './SyncError';

/** What a sync does to an Agent's own skill listing key. A key already in place is not news, so it is left out. */
export const listingRows = (settings?: ListingSettings): ListingChange[] =>
  (settings?.changes ?? []).filter((c) => ['add', 'update', 'remove'].includes(c.action));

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
            <b>{t('sync.listing.failed')}</b>
            <SyncError error={error} />
          </div>
        </div>
      )}
      {rows.length > 0 && (
        <section className="ss-list" aria-labelledby="sync-listing-title">
          <div className="flex items-center gap-2.5 px-4 py-3">
            <SlidersHorizontal size={16} className="text-ink-2" />
            <h2 id="sync-listing-title" className="flex-1 text-[15px] font-semibold">
              {t(settings?.applied ? 'sync.listing.written' : 'sync.listing.planned')}
            </h2>
          </div>
          {rows.map((c) => (
            <div key={`${c.file}/${c.key}`} className="ss-r !min-h-0 py-3 text-[13px]">
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <span className="flex flex-wrap items-center gap-x-3 gap-y-1 font-semibold">
                  {c.targets.map((name) => (
                    <span key={name} className="inline-flex items-center gap-1.5">
                      <AgentTile target={name} size="sm" />
                      {name}
                    </span>
                  ))}
                  <span className="ss-tag">{c.action}</span>
                </span>
                <span className="break-all font-mono text-[12px] text-ink-2">
                  {c.key} · {shortenHome(c.file)}
                </span>
              </div>
              <span
                className={`shrink-0 font-mono text-[12.5px] ${c.action === 'remove' ? 'line-through' : ''}`}
              >
                {c.action === 'remove'
                  ? c.current
                  : c.current
                    ? `${c.current} → ${c.value}`
                    : c.value}
              </span>
            </div>
          ))}
        </section>
      )}
    </>
  );
}
