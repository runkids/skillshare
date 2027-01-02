import { Fragment, type ReactNode } from 'react';

/** `t()` returns a string, so mark the values to show as code and cut the sentence around them. */
const OPEN = '\u0001';
const CLOSE = '\u0002';

/**
 * Translate `key` with `params`, showing the params named in `mono` as code.
 * Pass `t(key, marked(params, mono))` through `<MonoText>`.
 */
export const marked = (params: Record<string, string>, mono: string[]) =>
  Object.fromEntries(
    Object.entries(params).map(([k, v]) => [k, mono.includes(k) ? `${OPEN}${v}${CLOSE}` : v]),
  );

export default function MonoText({ text }: { text: string }): ReactNode {
  return text.split(new RegExp(`${OPEN}(.*?)${CLOSE}`)).map((part, i) => (
    <Fragment key={i}>
      {i % 2 ? (
        <bdi dir="ltr" className="font-mono text-ink">
          {part}
        </bdi>
      ) : (
        part
      )}
    </Fragment>
  ));
}
