import type { ReactNode } from 'react';
import type { MemoryMetadata } from '../../api/memory';
import { isolatedPath, formatDateTime, useI18n } from '../../i18n';
import { dateOf } from '../../lib/day';
import { statusText } from './memoryView';
import { linkPath } from './noteFixes';
import { day, isDue, momentOf, noteHead } from './noteProperties';

/** What the frontmatter says about a note, above its text. */
export default function NoteHead({
  rows,
  raw,
  meta = {},
  from,
  paths,
  link,
}: {
  rows: string[][];
  raw: Record<string, unknown>;
  meta?: MemoryMetadata;
  /** The note, which the paths of its sources start from. */
  from: string;
  paths: Set<string>;
  link: (path: string, name: string) => ReactNode;
}) {
  const { t, locale } = useI18n();
  const { tags, sources, verified, others } = noteHead(rows, raw, meta);
  const next = day(meta.stale_after);
  const date = (value: string) =>
    value && formatDateTime(dateOf(value), locale, { calendar: 'gregory', dateStyle: 'medium' });
  // With a time it is a moment, which can be another day here than the one written.
  const at = meta.stale_after === next ? NaN : momentOf(meta.stale_after);
  const facts: { key: string; label: string; value: ReactNode; title?: string }[] = [
    { key: 'type', label: t('memory.properties.type'), value: meta.type },
    {
      key: 'next',
      label: t('memory.properties.next'),
      value: next && (
        <span
          className={isDue(meta.stale_after) ? 'font-medium text-warn' : undefined}
          title={meta.stale_after}
        >
          {Number.isNaN(at)
            ? date(next)
            : formatDateTime(at, locale, {
                calendar: 'gregory',
                dateStyle: 'medium',
                timeStyle: 'short',
              })}
        </span>
      ),
    },
    {
      key: 'interval',
      label: t('memory.properties.interval'),
      value: meta.review_days && t('memory.recap.days', { count: meta.review_days }),
    },
    {
      key: 'verified',
      label: t('memory.properties.verified'),
      value: verified && [date(verified.at), verified.by, ...verified.more].join(' · '),
    },
    ...others.map(({ key, label, value }) => ({
      key: `.${key}`,
      label,
      value: value && <bdi>{value}</bdi>,
      title: key,
    })),
  ].filter(({ value }) => value);
  if (!meta.description && !meta.status && facts.length + tags.length + sources.length === 0)
    return null;
  return (
    <dl className="ss-notehead">
      {meta.description && (
        <div className="row lead">
          <dt className="sr-only">{t('memory.properties.description')}</dt>
          <dd dir="auto">{meta.description}</dd>
        </div>
      )}
      {meta.status && (
        <div>
          <dt className="sr-only">{t('memory.properties.status')}</dt>
          <dd
            className={`ss-st ${meta.status === 'stable' ? 'ok' : meta.status === 'deprecated' ? 'off' : 'warn'}`}
          >
            {meta.status === 'stable' ? t('memory.status.stable') : statusText(meta.status, t)}
          </dd>
        </div>
      )}
      {facts.map(({ key, label, value, title }) => (
        <div key={key}>
          <dt title={title}>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
      {tags.length > 0 && (
        <div className="row tags">
          <dt className="sr-only">{t('memory.properties.tags')}</dt>
          {tags.map((tag, at) => (
            <dd key={at}>
              <bdi>{tag}</bdi>
            </dd>
          ))}
        </div>
      )}
      {sources.length > 0 && (
        <div className="row">
          <dt>{t('memory.properties.sources')}</dt>
          <dd className="list">
            {sources.map(({ resource, title, more }, at) => {
              const to = linkPath(resource, from);
              const web = /^https?:\/\//i.test(resource);
              return (
                <span key={at}>
                  {web ? (
                    <a href={resource} target="_blank" rel="noopener noreferrer">
                      {title || resource}
                    </a>
                  ) : resource && paths.has(to) ? (
                    link(to, title || to)
                  ) : (
                    title || <bdi dir="ltr">{resource}</bdi>
                  )}
                  {/* Where a titled source leads stays in sight. */}
                  {(title || more) && (
                    <span className="more">
                      {[title && isolatedPath(resource.replace(/^https?:\/\//i, '')), more]
                        .filter(Boolean)
                        .join(' · ')}
                    </span>
                  )}
                </span>
              );
            })}
          </dd>
        </div>
      )}
    </dl>
  );
}
