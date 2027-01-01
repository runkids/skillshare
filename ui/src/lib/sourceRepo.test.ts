import { describe, expect, it } from 'vitest';
import { sourceRepo } from './sourceRepo';

describe('sourceRepo', () => {
  // The folder names are those of TestSource_TrackName in internal/install/source_test.go.
  it.each([
    ['openai/skills', 'GitHub', 'openai/skills', '_openai-skills'],
    ['github.com/runkids/my-skills', 'GitHub', 'runkids/my-skills', '_runkids-my-skills'],
    ['https://github.com/anthropics/skills', 'GitHub', 'anthropics/skills', '_anthropics-skills'],
    ['git@github.com:openai/skills.git', 'GitHub', 'openai/skills', '_openai-skills'],
    ['openai/skills/skills/pdf', 'GitHub', 'openai/skills', '_openai-skills'],
    ['https://github.com/openai/skills/tree/main/pdf', 'GitHub', 'openai/skills', '_openai-skills'],
    ['https://gitlab.com/team/my-repo.git', 'GitLab', 'team/my-repo', '_team-my-repo'],
    ['https://gitlab.com/a/b/c', 'GitLab', 'a/b/c', '_a-b-c'],
    ['https://gitlab.com/a/b/c/-/tree/main/pdf', 'GitLab', 'a/b/c', '_a-b-c'],
    ['onprem.gitlab.internal/a/b/c/d', 'onprem.gitlab.internal', 'a/b/c/d', '_a-b-c-d'],
    ['https://bitbucket.org/team/repo/src/main/pdf', 'Bitbucket', 'team/repo', '_team-repo'],
    ['ssh://git@git.acme.dev:22/a/b.git//pdf', 'git.acme.dev', 'a/b', '_a-b'],
    ['ado:org/proj/repo', 'Azure DevOps', 'org/proj/repo', '_org-proj-repo'],
    [
      'https://dev.azure.com/org/proj/_git/repo/pdf',
      'Azure DevOps',
      'org/proj/repo',
      '_org-proj-repo',
    ],
    ['git@ssh.dev.azure.com:v3/org/proj/repo', 'Azure DevOps', 'org/proj/repo', '_org-proj-repo'],
    [
      'https://org.visualstudio.com/proj/_git/repo',
      'Azure DevOps',
      'org/proj/repo',
      '_org-proj-repo',
    ],
    [
      'https://dev.azure.com/org/My%20App/_git/repo',
      'Azure DevOps',
      'org/My App/repo',
      '_org-My App-repo',
    ],
    ['https://git.acme.dev/skills.git', 'git.acme.dev', 'skills', '_skills'],
    ['file:///tmp/remotes/team-repo', 'Git', 'team-repo', '_team-repo'],
    ['file:///srv/skills//pdf', 'Git', 'skills', '_pdf'],
  ])('reads %s', (source, host, repo, folder) => {
    expect(sourceRepo(source)).toEqual({ host, repo, folder });
  });

  it.each(['', 'runkids', 'runkids/', 'github.com/runkids', '~/skills/pdf', 'C:\\skills\\pdf'])(
    'names no repository for %j',
    (source) => {
      expect(sourceRepo(source)).toBeNull();
    },
  );
});
