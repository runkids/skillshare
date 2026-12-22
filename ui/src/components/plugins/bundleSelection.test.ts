import { describe, expect, it } from 'vitest';
import type { Bundle, BundlePluginInfo } from '../../api/bundles';
import {
  buildRequest,
  draftFromBundle,
  initialDraft,
  leaveOut,
  mentions,
  picked,
  takenFailure,
  takenServers,
  takenSkills,
} from './bundleSelection';

const plugin: BundlePluginInfo = {
  name: 'aws-core',
  path: '.',
  skills: [
    { name: 'aws-cdk', relPath: 'skills/aws-cdk', mentions: ['aws-mcp'] },
    { name: 'aws-iam', relPath: 'skills/aws-iam' },
    { name: 'aws-lambda', relPath: 'skills/aws-lambda' },
  ],
  mcpServers: [{ name: 'aws-mcp', server: { command: 'uvx' } }],
};
const source = { source: '/demo/aws-core' };
const none = new Set<string>();

describe('buildRequest', () => {
  it('lists the ticked skills when new ones are left out', () => {
    const draft = { ...initialDraft(plugin), skills: ['aws-cdk', 'aws-iam'] };
    const request = buildRequest(source, plugin, draft, none, none);
    expect(request.skills).toEqual({ include: ['aws-cdk', 'aws-iam'] });
    expect(request.mcp).toEqual({ include: ['aws-mcp'] });
  });

  it('excludes the unticked skills, and the taken one, when new ones are added', () => {
    const draft = {
      ...initialDraft(plugin),
      skillMode: 'exclude' as const,
      skills: ['aws-cdk', 'aws-lambda'],
    };
    const request = buildRequest(source, plugin, draft, new Set(['aws-lambda']), none);
    expect(request.skills).toEqual({ exclude: ['aws-iam', 'aws-lambda'] });
  });

  it('never sends a taken name in include mode', () => {
    const request = buildRequest(
      source,
      plugin,
      initialDraft(plugin),
      new Set(['aws-lambda']),
      new Set(['aws-mcp']),
    );
    expect(request.skills).toEqual({ include: ['aws-cdk', 'aws-iam'] });
    expect(request.mcp).toBeUndefined();
  });

  it('sends the Agents only when they are not the defaults', () => {
    const own = buildRequest(
      source,
      plugin,
      { ...initialDraft(plugin), targets: ['claude'] },
      none,
      none,
    );
    expect(own.mcp?.targets).toEqual(['claude']);
    expect(buildRequest(source, plugin, initialDraft(plugin), none, none).mcp).not.toHaveProperty(
      'targets',
    );
  });
});

describe('taken names', () => {
  const skills = [
    { relPath: 'aws-lambda' },
    { relPath: 'aws2/aws-iam', bundle: 'other' },
    { relPath: 'aws2/aws-cdk', bundle: 'aws-core' },
  ];

  it('holds a skill another owner has at its destination', () => {
    expect([...takenSkills(plugin, '', skills, 'aws-core')]).toEqual(['aws-lambda']);
  });

  it('follows the folder and leaves the bundle its own skills', () => {
    expect([...takenSkills(plugin, '/aws2/', skills, 'aws-core')]).toEqual(['aws-iam']);
  });

  it('reads the folder as the server joins it', () => {
    expect([...takenSkills(plugin, 'aws2//./', skills, 'aws-core')]).toEqual(['aws-iam']);
  });

  it('holds a server the bundle did not add', () => {
    expect([...takenServers(plugin, ['aws-mcp'], [])]).toEqual(['aws-mcp']);
    expect(takenServers(plugin, ['aws-mcp'], ['aws-mcp']).size).toBe(0);
  });
});

describe('mentions', () => {
  it('names the selected skills that mention a server left out', () => {
    const chosen = picked(plugin, { ...initialDraft(plugin), mcps: [] }, none, none);
    expect(mentions(plugin, chosen)).toEqual([{ server: 'aws-mcp', skills: ['aws-cdk'] }]);
  });

  it('says nothing once the server is selected', () => {
    expect(mentions(plugin, picked(plugin, initialDraft(plugin), none, none))).toEqual([]);
  });
});

describe('draftFromBundle', () => {
  const bundle: Bundle = {
    name: 'aws-core',
    source: '/demo/aws-core',
    into: 'aws2',
    skills: { include: ['aws-cdk', 'gone'] },
    mcp: { exclude: [], targets: ['claude'] },
  };

  it('prefills the selection, folder, Agents and name', () => {
    expect(draftFromBundle(plugin, bundle)).toEqual({
      skills: ['aws-cdk'],
      skillMode: 'include',
      mcps: ['aws-mcp'],
      mcpMode: 'exclude',
      targets: ['claude'],
      name: 'aws-core',
      into: 'aws2',
    });
  });

  it('reads an empty exclude list as everything', () => {
    const draft = draftFromBundle(plugin, { ...bundle, skills: { exclude: [] } });
    expect(draft.skillMode).toBe('exclude');
    expect(draft.skills).toEqual(['aws-cdk', 'aws-iam', 'aws-lambda']);
  });
});

describe('the audit and the server', () => {
  it('leaves out the skill the audit stopped, named by its path', () => {
    const draft = { ...initialDraft(plugin), into: 'aws2' };
    const items = [{ kind: 'skill' as const, name: 'aws2/aws-iam', action: 'blocked' as const }];
    expect(leaveOut(plugin, draft, items).skills).toEqual(['aws-cdk', 'aws-lambda']);
  });

  it('recognises a refusal over a name that is taken', () => {
    expect(
      takenFailure(
        'skill "aws-lambda" already exists in /skills and is not owned by bundle "b"; use --into x',
      ),
    ).toEqual({ kind: 'skill', name: 'aws-lambda' });
    expect(takenFailure('something else')).toBeNull();
  });
});
