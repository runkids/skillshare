/** Config and scripts in colour, wrapped so a long line stays under its own indent. */
import { useMemo } from 'react';
import CopyButton from '../CopyButton';
import { useT } from '../../i18n';
import { highlightLines } from '../../lib/highlight';

const flat = (v: unknown[]) => `[${v.map((x) => JSON.stringify(x)).join(', ')}]`;
/** JSON laid out the way Prettier does for a config file: a key on each line, a list of plain values on one while it fits. */
export const pretty = (v: unknown, pad = '', width = 72): string => {
  if (!v || typeof v !== 'object') return JSON.stringify(v);
  const next = `${pad}  `;
  if (Array.isArray(v)) {
    if (v.every((x) => !x || typeof x !== 'object') && pad.length + flat(v).length <= width)
      return flat(v);
    return `[\n${v.map((x) => next + pretty(x, next, width)).join(',\n')}\n${pad}]`;
  }
  if (!Object.keys(v).length) return '{}';
  return `{\n${Object.entries(v)
    .map(([k, x]) => `${next}${JSON.stringify(k)}: ${pretty(x, next, width)}`)
    .join(',\n')}\n${pad}}`;
};

/** The copy button in the top corner of a code block; its width stays the same once it has copied. */
export function HookCopy({ value, title }: { value: string; title: string }) {
  const t = useT();
  return (
    <CopyButton
      value={value}
      title={title}
      copiedLabel={t('mcp.copied')}
      copiedLabelClassName="sr-only"
      errorMessage={t('memory.copyFailed')}
      size={14}
      className="hc-copy"
    />
  );
}

export default function HookCode({
  text,
  lang,
  copy = text,
  marks,
  className = '',
}: {
  text: string;
  lang: string;
  /** What the button copies, when `text` is laid out differently from the original. */
  copy?: string;
  /** 0-based lines that differ from the other side. */ marks?: number[];
  className?: string;
}) {
  const t = useT();
  const lines = useMemo(() => highlightLines(text.replace(/\n$/, ''), lang), [text, lang]);
  const raw = text.split('\n');
  return (
    <div className={`hc-code ss-code ${className}`}>
      <div className="min-w-0 flex-1">
        {lines.map((l, i) => {
          const n = (raw[i]?.match(/^\s*/)?.[0].length ?? 0) + 2;
          return (
            <div
              key={i}
              className={marks?.includes(i) ? 'mk' : undefined}
              style={{ paddingLeft: `${n}ch`, textIndent: `-${n}ch` }}
            >
              {raw[i] ? l : ' '}
            </div>
          );
        })}
      </div>
      <HookCopy value={copy} title={t('common.copy')} />
    </div>
  );
}
