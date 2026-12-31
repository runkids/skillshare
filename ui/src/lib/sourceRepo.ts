/** The git repository an install source points at. */
export interface SourceRepo {
  /** 'GitHub', another known service, or the host as typed; 'Git' for a file:// remote. */
  host: string;
  /** `owner/repo`, with every group in between where the host has them. */
  repo: string;
  /** The folder tracking it makes in the source, unless a name is given. */
  folder: string;
}

const HOSTS: Record<string, string> = {
  'github.com': 'GitHub',
  'gitlab.com': 'GitLab',
  'bitbucket.org': 'Bitbucket',
  'dev.azure.com': 'Azure DevOps',
  'ssh.dev.azure.com': 'Azure DevOps',
};

/**
 * Reads the repository out of what is typed as an install source, or null while it names none.
 * Follows `ParseSource` and `TrackName` in `internal/install/source.go`, for a picture only; the
 * server decides the real name. It does not know the hosts added in the config.
 */
export function sourceRepo(source: string): SourceRepo | null {
  const value = source
    .trim()
    .replace(/^ado:/, 'https://dev.azure.com/')
    .replace(/^https?:\/\/([^./]+)\.visualstudio\.com\//, 'https://dev.azure.com/$1/');
  const file = value.match(/^file:\/\/(.+?)(?:\/\/(.+))?$/);
  if (file) {
    const last = (path: string) => path.split('/').filter(Boolean).pop();
    const name = last(file[1]);
    // A folder inside it gives its own name to the clone.
    return name ? { host: 'Git', repo: name, folder: tracked(last(file[2] ?? '') ?? name) } : null;
  }
  if (/^[/~.]/.test(value) || /^[a-zA-Z]:[\\/]/.test(value)) return null;

  const ssh =
    value.match(/^ssh:\/\/(?:[^@/]+@)?([^/:]+)(?::\d+)?\/(.+)$/) ??
    value.match(/^[^@:\s]+@([^:\s]+):(.+)$/);
  if (ssh) return named(ssh[1], ssh[2].split('//')[0].split('/'));

  const web = value.replace(/^https?:\/\//, '');
  const parts = web.split('/').filter(Boolean);
  const hasHost = web !== value || parts[0]?.includes('.');
  const host = (hasHost && parts.shift()?.replace(/^.*@/, '')) || 'github.com';
  return named(host, repoParts(host.toLowerCase(), parts).map(decoded));
}

/** The part of a web address's path that is the repository; the rest is a folder inside it. */
function repoParts(host: string, parts: string[]): string[] {
  const git = parts.findIndex((p) => p.endsWith('.git'));
  if (host !== 'github.com' && git >= 0) return parts.slice(0, git + 1);
  if (host === 'dev.azure.com' || parts.includes('_git')) {
    const [org, project, repo] = parts.filter((p) => p !== '_git');
    return repo ? [org, project, repo] : [];
  }
  const web = parts.indexOf(host.includes('bitbucket') ? 'src' : '-');
  if (web > 1) return parts.slice(0, web);
  // GitLab nests groups, so all of it is the repository.
  return /gitlab|jihulab|bitbucket/.test(host) ? parts : parts.slice(0, 2);
}

function decoded(part: string): string {
  try {
    return decodeURIComponent(part);
  } catch {
    return part;
  }
}

function named(host: string, path: string[]): SourceRepo | null {
  const parts = path.filter(Boolean);
  if (host === 'ssh.dev.azure.com' && parts[0] === 'v3') parts.shift();
  // One name alone may be an owner still being typed, unless `.git` ends it.
  if (parts.length < 2 && !parts[0]?.endsWith('.git')) return null;
  const repo = parts.join('/').replace(/\.git$/, '');
  return {
    host: HOSTS[host.toLowerCase()] ?? host,
    repo,
    folder: tracked(repo.replace(/\//g, '-')),
  };
}

/** The folder name of a tracked repo: `_` in front, once. */
export const tracked = (name: string) => (name.startsWith('_') ? name : `_${name}`);
