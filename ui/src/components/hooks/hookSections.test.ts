import { describe, expect, it } from 'vitest';
import type { useT } from '../../i18n';
import { hookSections, targetSection } from './hookSections';
import { checkBinding, emptyBinding, newRow } from './hooksView';
import type { BindingDraft } from './hooksView';

const t = ((key: string) => key) as ReturnType<typeof useT>;

const commands = (...events: string[]): BindingDraft => ({
  ...emptyBinding('claude'),
  rows: events.map((event) => ({ ...newRow('claude', event), command: './check.sh' })),
});

function sections(drafts: Record<string, BindingDraft>, name = 'lint', nameError = '') {
  const order = Object.keys(drafts);
  const agentOf = (key: string) => (key === 'claude-work' ? 'claude' : key);
  return hookSections({
    t,
    name,
    nameError,
    order,
    agentOf,
    labelOf: (key) => key,
    draftOf: (key) => drafts[key],
    checks: Object.fromEntries(order.map((key) => [key, checkBinding(agentOf(key), drafts[key])])),
  });
}
const target = (groups: ReturnType<typeof hookSections>, key: string) =>
  groups[1].items.find((item) => item.id === targetSection(key));

describe('hook dialog sections', () => {
  it('lists the name, the targets, then each ticked target in order', () => {
    expect(
      sections({ codex: commands('Stop'), 'claude-work': commands('Stop') }).flatMap((g) =>
        g.items.map((item) => item.id),
      ),
    ).toEqual(['basics', 'targets', 'target-codex', 'target-claude-work']);
  });

  it('shows an account target with its Agent', () => {
    expect(target(sections({ 'claude-work': commands('Stop') }), 'claude-work')?.agent).toBe(
      'claude',
    );
  });

  it('counts the commands of a filled target and marks it filled', () => {
    const item = target(sections({ claude: commands('Stop', 'PostToolUse') }), 'claude');
    expect([item?.summary, item?.done]).toEqual(['hooks.commandCount.other', true]);
  });

  it('says an unfilled target is not filled, without marking it wrong', () => {
    const item = target(sections({ claude: emptyBinding('claude') }), 'claude');
    expect([item?.summary, item?.bad]).toEqual(['hooks.tabUnfilled', undefined]);
  });

  it('marks a target whose command has no event', () => {
    expect(target(sections({ claude: commands('') }), 'claude')?.bad).toBe(true);
  });

  it('says a filled Git target is filled instead of counting rows', () => {
    const git = {
      ...emptyBinding('git'),
      native: 'commands:\n  tool.check:\n    events: [pre-commit]\n    command: ./check.sh\n',
    };
    expect(target(sections({ git }), 'git')?.summary).toBe('common.filledIn');
  });

  it('says a blank name is not filled in the same words as a target', () => {
    expect(sections({}, '')[0].items[0].summary).toBe('hooks.tabUnfilled');
  });

  it('marks the name when it breaks the naming rule', () => {
    expect(sections({}, 'a b', 'bad name')[0].items[0].bad).toBe(true);
  });
});
