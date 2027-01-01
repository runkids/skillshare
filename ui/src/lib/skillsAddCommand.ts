/** A pasted `npx skills add` command (vercel-labs/skills), reduced to what the install dialog uses. */
export type SkillsAddCommand = {
  source: string;
  /** Skill names picked with --skill; empty means no pick (or '*'). */
  skills: string[];
  /** Set when a hub entry, not a pasted command, names the skill. */
  hub?: boolean;
};

const RUNNERS = [['npx'], ['pnpx'], ['bunx'], ['pnpm', 'dlx'], ['yarn', 'dlx'], ['bun', 'x']];

// Shell-style words: quotes group, and outside quotes a backslash escapes only whitespace, a quote
// or a backslash, so `my\ skill` stays one word while Windows paths such as C:\Users and
// "C:\my skill\" keep their backslashes.
function tokens(value: string): string[] {
  const words: string[] = [];
  let word: string | null = null;
  let quote: string | null = null;
  for (let i = 0; i < value.length; i++) {
    const c = value[i];
    if (c === '\\' && !quote && /[\s"'\\]/.test(value[i + 1] ?? '')) {
      word = (word ?? '') + value[++i];
    } else if (quote) {
      if (c === quote) quote = null;
      else word += c;
    } else if (/\s/.test(c)) {
      if (word !== null) words.push(word);
      word = null;
    } else {
      word ??= '';
      if (c === '"' || c === "'") quote = c;
      else word += c;
    }
  }
  if (word !== null) words.push(word);
  return words;
}

/**
 * Parses `npx skills add <source> --skill a --skill=b -s c d`. Other options
 * (-g, -a, -y, --copy, --all, --metadata, ...) are dropped: targets decide those in skillshare.
 * Returns null when the value is not such a command.
 */
export function parseSkillsAddCommand(value: string): SkillsAddCommand | null {
  let args = tokens(value.trim().replace(/^\$\s+/, ''));
  const runner = RUNNERS.find((r) => r.every((word, i) => args[i] === word));
  if (runner) {
    args = args.slice(runner.length);
    while (args[0] === '-y' || args[0] === '--yes') args = args.slice(1);
  }
  if (!/^skills(@\S+)?$/.test(args[0] ?? '') || args[1] !== 'add') return null;

  let source = '';
  const skills: string[] = [];
  // Option values follow upstream's parseAddOptions: --skill, --agent and --subagent take every
  // bare word up to the next flag, and --metadata takes exactly one value.
  let list: 'skill' | 'skip' | null = null;
  let skipNext = false;
  for (const arg of args.slice(2)) {
    if (skipNext) {
      skipNext = false;
    } else if (arg.startsWith('-')) {
      const [flag, inline] = arg.split(/=(.*)/s);
      list = null;
      if (flag === '--skill' || flag === '-s') {
        if (inline === undefined) list = 'skill';
        else skills.push(inline);
      } else if (inline === undefined && ['-a', '--agent', '--subagent'].includes(flag)) {
        list = 'skip';
      } else if (inline === undefined && flag === '--metadata') {
        skipNext = true;
      }
    } else if (list === 'skill') {
      skills.push(arg);
    } else if (list !== 'skip' && !source) {
      source = arg;
    }
  }
  if (!source) return null;
  // GitHub shorthand owner/repo@skill names one skill, as upstream's source parser reads it.
  // Local paths (./, ../, ~, /, C:) come first upstream and keep their @.
  const shorthand = source.match(/^((?![.~])[^/:]+\/[^/@]+)@(.+)$/);
  if (shorthand) {
    source = shorthand[1];
    skills.push(shorthand[2]);
  }
  return { source, skills: skills.includes('*') ? [] : skills };
}

/** The request of a hub entry; null when it stands for its whole source. */
export function hubEntryRequest(source: string, skill?: string): SkillsAddCommand | null {
  return skill ? { source: source.trim(), skills: [skill], hub: true } : null;
}

export type RequestedSkills<T> = {
  /** The items to preselect. */
  picked: T[];
  /** Requests that several items share as their name; the user has to choose. */
  shared: string[];
  /** Requests that no item answers. */
  missing: string[];
};

/**
 * What a pasted command or a hub entry asks to preselect among the discovered items, or null to
 * keep the default selection: no command, a different source, or no --skill (or '*').
 *
 * Each request follows the terminal's rule (`namedSkill` in cmd/skillshare/search_batch.go), so
 * both install the same skill: the only item with that name, in any letter case, or else the item
 * at exactly that path, which is how a hub made from installed skills names one. For a hub entry a
 * source that is one skill's own folder is that skill, whatever its name there.
 */
export function requestedSkills<T extends { name: string; path: string }>(
  command: SkillsAddCommand | null,
  source: string,
  items: T[],
): RequestedSkills<T> | null {
  if (command?.source !== source || command.skills.length === 0) return null;
  const picked = new Set<T>();
  const shared: string[] = [];
  const missing: string[] = [];
  for (const skill of command.skills) {
    const named = items.filter((i) => i.name.toLowerCase() === skill.toLowerCase());
    const onlyRoot = command.hub && items.length === 1 && items[0].path === '.';
    const item =
      named.length === 1
        ? named[0]
        : (items.find((i) => i.path === skill) ?? (onlyRoot ? items[0] : undefined));
    if (item) picked.add(item);
    else (named.length > 1 ? shared : missing).push(skill);
  }
  return { picked: items.filter((i) => picked.has(i)), shared, missing };
}
