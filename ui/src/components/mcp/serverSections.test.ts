import { describe, expect, it } from 'vitest';
import type { useT } from '../../i18n';
import { initialServerDraft, validateServerDraft, type ServerDraft } from './mcpServerDraft';
import { serverSections, type SectionInput } from './serverSections';

const t = ((key: string) => key) as ReturnType<typeof useT>;

function sections(change: Partial<ServerDraft>, input: Partial<SectionInput> = {}) {
  const off = input.off ?? false;
  const draft = { ...initialServerDraft(undefined, 'docs', [], off), command: 'docs', ...change };
  return serverSections({
    t,
    draft,
    validation: validateServerDraft(draft, off, false, [], t),
    off,
    serve: false,
    isProject: false,
    order: ['claude', 'codex', 'pi', 'claude-unno'],
    accountAgents: { 'claude-unno': 'claude' },
    optionAgents: ['claude', 'codex'],
    extraAgents: [],
    ...input,
  });
}
const ids = (groups: ReturnType<typeof serverSections>) =>
  groups.flatMap((g) => g.items.map((item) => item.id));

describe('server dialog sections', () => {
  it('gives each ticked Agent one section, with an account folded into its Agent', () => {
    expect(ids(sections({ targets: ['claude-unno', 'codex', 'claude'] }))).toEqual([
      'connection',
      'scope',
      'tools',
      'targets',
      'agent-claude',
      'agent-codex',
    ]);
  });

  it('keeps the section of an unticked Agent that has fields typed', () => {
    expect(ids(sections({ targets: [], agentOptions: { codex: '{"a": 1}' } }))).toContain(
      'agent-codex',
    );
  });

  it('marks an Agent whose fields are not a JSON object', () => {
    const agents = sections({ targets: ['codex'], agentOptions: { codex: '[1]' } })[1].items;
    expect(agents.find((item) => item.id === 'agent-codex')?.bad).toBe(true);
  });

  it('gives a ticked Pi its own section in target order', () => {
    expect(ids(sections({ targets: ['pi', 'codex'] })).slice(-2)).toEqual(['agent-codex', 'pi']);
  });

  it('leaves an off switch with its name and targets', () => {
    expect(ids(sections({ targets: ['claude'] }, { off: true }))).toEqual([
      'connection',
      'targets',
    ]);
  });

  it('offers no tools or Pi section when serving skills', () => {
    expect(
      ids(sections({ targets: ['pi'] }, { serve: true })).filter((id) =>
        ['tools', 'pi'].includes(id),
      ),
    ).toEqual([]);
  });

  it('marks the connection filled once it has a name and a command', () => {
    expect(sections({})[0].items[0].done).toBe(true);
  });

  it('sums up Pi in plain words: whether it is on, and how it hands over tools', () => {
    const pi = sections({
      targets: ['pi'],
      piOptions: '{"enabled": false, "exposure": "direct"}',
    })[1].items.find((item) => item.id === 'pi');
    expect(pi?.summary).toBe('mcp.nav.piOff · mcp.piExposureShort.direct');
  });

  it('says a Pi entry has settings when it holds more than the switch and exposure', () => {
    const pi = sections({ targets: ['pi'], piOptions: '{"timeout": 120}' })[1].items.find(
      (item) => item.id === 'pi',
    );
    expect(pi?.summary).toBe('mcp.nav.piOn · mcp.nav.piDefault · mcp.agentOptionsSet');
  });

  it('keeps an unticked Pi listed while its settings stop the save', () => {
    const pi = sections({ targets: [], piOptions: '{' })[1].items.find((item) => item.id === 'pi');
    expect(pi?.bad).toBe(true);
  });

  it('keeps an unticked Pi listed while its settings are cleared to be retyped', () => {
    expect(ids(sections({ targets: [] }, { extraAgents: ['pi'] }))).toContain('pi');
  });

  it('leaves Loads in out of a project, which always loads its own servers', () => {
    expect(ids(sections({}, { isProject: true }))).not.toContain('scope');
  });
});
