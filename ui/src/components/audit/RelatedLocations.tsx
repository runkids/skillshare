import type { AuditFinding } from '../../api/client';
import { useT } from '../../i18n';

type Locations = NonNullable<AuditFinding['relatedLocations']>;

export default function RelatedLocations({
  locations,
  inline = false,
}: {
  locations: Locations;
  inline?: boolean;
}) {
  const t = useT();
  const title = `${t('audit.related.title')} (${locations.length})`;
  const rows = locations.map(({ file, line, kind, snippet }) => (
    <span key={`${file}:${line}`} className="mt-2 flex min-w-0 flex-col gap-1">
      <span className="flex flex-wrap items-baseline gap-x-2 text-xs text-ink-2">
        <bdi className="font-mono [overflow-wrap:anywhere]" dir="ltr">
          {file}:{line}
        </bdi>
        {kind === 'membership-check'
          ? t('audit.related.membership')
          : kind === 'comparison'
            ? t('audit.related.comparison')
            : t('audit.related.reference')}
      </span>
      <code dir="ltr" className="ss-code block !overflow-x-auto !px-3 !py-2">
        {snippet}
      </code>
    </span>
  ));

  // Resource details already have a button that expands the whole finding.
  if (inline)
    return (
      <span className="text-xs text-ink-2">
        {title}
        {rows}
      </span>
    );
  return (
    <details className="min-w-0">
      <summary className="cursor-pointer text-xs font-medium text-ink-2 hover:text-ink">
        {title}
      </summary>
      {rows}
    </details>
  );
}
