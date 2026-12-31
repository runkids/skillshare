import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import MarkdownView from './MarkdownView';

const view = (md: string, breaks?: boolean) =>
  render(<MarkdownView breaks={breaks}>{md}</MarkdownView>).container;

describe('MarkdownView', () => {
  it('renders HTML such as <details> but drops scripts and event handlers', () => {
    const html = view(
      '<details><summary>More</summary>\n\nhidden\n\n</details>\n\n<script>alert(1)</script>\n<img src="x" onerror="alert(1)">',
    ).innerHTML;
    expect([
      html.includes('<details>'),
      html.includes('<script'),
      html.includes('onerror'),
    ]).toEqual([true, false, false]);
  });

  it('marks the blocks that hold the lines asked for, counted from the top of the file', () => {
    const marked = (md: string, start: number, end: number) =>
      [
        ...(render(
          <MarkdownView passage={{ start, end }}>{md}</MarkdownView>,
        ).container.querySelector('[data-passage]')?.children ?? []),
      ].map((el) => el.textContent?.trim());
    const body = '# A\n\none\ntwo\n\n## B\n\n<b>three</b>\n';
    expect(marked(body, 4, 6)).toEqual(['one\ntwo', 'B']);
    for (const eol of ['\n', '\r\n'])
      expect(marked(`---\ntype: x\n---\n\n${body}`.replaceAll('\n', eol), 12, 12)).toEqual([
        'three',
      ]);
    expect(marked(`\uFEFF---\ntype: x\n---\n${body}`, 9, 9)).toEqual(['B']);
  });

  it('puts facts in place of the rows they stand for and keeps the others as written', () => {
    const rows = [
      ...render(
        <MarkdownView facts={[{ key: 'status', label: 'State', value: 'a draft' }]}>
          {'---\nstatus: draft\nowner: ops\n---\n'}
        </MarkdownView>,
      ).container.querySelectorAll('dl > div'),
    ].map((row) => row.textContent);
    expect(rows).toEqual(['Statea draft', 'ownerops']);
  });
});
