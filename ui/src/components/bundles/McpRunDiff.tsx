import { useT } from '../../i18n';
import { markWords, parseRunDiff } from './runDiff';

/** How an update changes what a server runs: per field, the old value over the new, the changed words marked. */
export default function McpRunDiff({ details }: { details: string[] }) {
  const t = useT();
  const { changes, also, other } = parseRunDiff(details);
  return (
    <span className="flex flex-col gap-2.5">
      {/* An added server's command or URL comes first, then what it receives. */}
      {other.map((line) => (
        <span key={line} className="font-mono text-xs break-all text-ink-2">
          {line}
        </span>
      ))}
      {changes.map((c) => (
        <span key={c.field} className="flex flex-col gap-1">
          <span className="font-mono text-xs text-ink-3">{c.field}</span>
          <span className="flex flex-col overflow-hidden rounded-[var(--r-inner)] border border-line-soft bg-sunken font-mono text-xs">
            {c.before !== undefined && (
              <Line
                sign="−"
                tone="bad"
                value={c.before}
                other={c.after ?? ''}
                label={t('bundle.runDiff.before')}
              />
            )}
            {c.after !== undefined && (
              <Line
                sign="+"
                tone="ok"
                value={c.after}
                other={c.before ?? ''}
                label={t('bundle.runDiff.after')}
              />
            )}
          </span>
        </span>
      ))}
      {also.length > 0 && (
        <span className="text-xs text-ink-3">
          {t('bundle.runDiff.also', { fields: also.join(', ') })}
        </span>
      )}
    </span>
  );
}

function Line({
  sign,
  tone,
  value,
  other,
  label,
}: {
  sign: string;
  tone: 'ok' | 'bad';
  value: string;
  other: string;
  label: string;
}) {
  const words = other ? markWords(value, other) : [{ text: value, changed: false }];
  return (
    <span className="flex gap-2 px-2.5 py-1.5 [&+&]:border-t [&+&]:border-line-soft">
      <span
        className={`shrink-0 select-none ${tone === 'ok' ? 'text-ok' : 'text-bad'}`}
        aria-label={label}
      >
        {sign}
      </span>
      <span className="min-w-0 break-all text-ink-2">
        {words.map((w, i) => (
          <span key={i}>
            {i > 0 && ' '}
            {w.changed ? (
              <mark
                className={`rounded-[3px] px-0.5 text-ink ${tone === 'ok' ? 'bg-ok-bg' : 'bg-bad-bg'}`}
              >
                {w.text}
              </mark>
            ) : (
              w.text
            )}
          </span>
        ))}
      </span>
    </span>
  );
}
