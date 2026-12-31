import { describe, expect, it } from 'vitest';
import { parseSkillMarkdown, type Frontmatter } from './frontmatter';
import { applyEdits } from './frontmatterEdit';

const KEY = 'disable-model-invocation';

function edit(content: string, change: (fm: Frontmatter) => Frontmatter, body?: string) {
  const parsed = parseSkillMarkdown(content);
  return applyEdits(parsed, change(parsed.frontmatter), body ?? parsed.body);
}

const without = (key: string) => (fm: Frontmatter) => {
  const next = { ...fm };
  delete next[key];
  return next;
};

const headers = {
  comments: '# top\nname: "x" # why\n\n# about tools\ndescription: \'Old\'\n# end\n',
  'block list': 'name: x\nallowed-tools:\n- Read\n- Grep # search\n',
  'four spaces': 'name:   x\nmetadata:\n    a: 1 # one\n    b:\n        - c\n',
  'folded text': 'description: >-\n  one\n  two\n\nname: x\n',
  'text last': 'name: x\ndescription: |\n  one\n  two\n',
  'flow and numbers': 'name: x\nmetadata: { "a": [ 1,2 ], v: 1.10, t: 0.00000010 }\n',
  anchors: 'metadata: &m\n  a: 1\nother: *m\n',
  'empty value': 'name: x\nwhen_to_use:\n',
  'only a comment': '# nothing yet\n',
  empty: '',
};

describe('applyEdits', () => {
  for (const [name, header] of Object.entries(headers)) {
    for (const eol of ['\n', '\r\n']) {
      it(`adds one line and takes it out again: ${name}, ${JSON.stringify(eol)}`, () => {
        const file = (h: string) => `---\n${h}---\n\n# Body\n`.replace(/\n/g, eol);
        const on = edit(file(header), (fm) => ({ ...fm, [KEY]: true }));
        expect(on).toBe(file(`${header}${KEY}: true\n`));
        expect(edit(on, without(KEY))).toBe(file(header));
      });
    }
  }

  it.each([
    [
      'a quoted value and its comment',
      '# top\nname: "x" # why\nlicense: \'MIT\'\n',
      (fm: Frontmatter) => ({ ...fm, name: 'y' }),
      "# top\nname: y # why\nlicense: 'MIT'\n",
    ],
    [
      'a comment beside a value that becomes several lines',
      'description: old # note\nname: x\n',
      (fm: Frontmatter) => ({ ...fm, description: 'Use when: asked' }),
      '# note\ndescription: >-\n  Use when: asked\nname: x\n',
    ],
    [
      'a comment beside a value that was empty',
      'when_to_use: # note\nname: x\n',
      (fm: Frontmatter) => ({ ...fm, when_to_use: 'new' }),
      'when_to_use: new # note\nname: x\n',
    ],
    [
      'one key of a nested block',
      'metadata:\n    # who\n    author: "me"\n    targets: [claude]\nname: x\n',
      (fm: Frontmatter) => ({ ...fm, metadata: { author: 'me', targets: ['codex'], extra: '' } }),
      'metadata:\n    # who\n    author: "me"\n    targets: [codex]\n    extra: ""\nname: x\n',
    ],
    [
      'the digits of numbers beside an edited one',
      'metadata: { v: 1.10, id: 9007199254740993, n: 1 }\n',
      (fm: Frontmatter) => ({ ...fm, metadata: { ...(fm.metadata as Frontmatter), n: 2 } }),
      'metadata:\n  v: 1.10\n  id: 9007199254740993\n  n: 2\n',
    ],
    [
      'the comments of a list that gains and loses items',
      'tags: # why\n- a # first\n# about b\n- b\n- c\n',
      (fm: Frontmatter) => ({ ...fm, tags: ['x y', 'a', 'c', 'd'] }),
      'tags: # why\n- x y\n- a # first\n# about b\n- c\n- d\n',
    ],
    [
      'the comment of a folded value',
      'description: >- # why\n  old\nname: x\n',
      (fm: Frontmatter) => ({ ...fm, description: 'new' }),
      'description: new # why\nname: x\n',
    ],
    [
      'a list written one item per line',
      'allowed-tools:\n  - Read\n# next\nname: x\n',
      (fm: Frontmatter) => ({ ...fm, 'allowed-tools': ['Read', 'Grep'] }),
      'allowed-tools:\n  - Read\n  - Grep\n# next\nname: x\n',
    ],
    [
      'the comment below a removed block',
      'metadata:\n  a: 1\n\n# about name\nname: x\n',
      without('metadata'),
      '\n# about name\nname: x\n',
    ],
  ])('keeps %s', (_, header, change, want) => {
    expect(edit(`---\n${header}---\nBody\n`, change)).toBe(`---\n${want}---\nBody\n`);
  });

  it('rewrites the header when removing an anchor would break another field', () => {
    const saved = edit('---\nbase: &b\n  a: 1\nmetadata: *b\n---\nBody\n', without('base'));
    expect(parseSkillMarkdown(saved).frontmatter).toEqual({ metadata: { a: 1 } });
  });

  it.each(['\r\n', '\n'])(
    'keeps \\r\\n in a body the textarea reports with \\n, header %j',
    (eol) => {
      const content = `---${eol}name: x${eol}---${eol}One\r\nTwo\r\n`;
      expect(edit(content, (fm) => fm, 'One\nTwo\nThree\n')).toBe(`${content}Three\r\n`);
    },
  );

  it('starts a header in a file that has none', () => {
    expect(edit('# Body\n', () => ({ name: 'x' }))).toBe('---\nname: x\n---\n# Body\n');
  });
});
