import type { PluginOption } from '../../api/plugins';

/** The Claude Code release that first reads plugin options from user settings. */
export const OPTIONS_CLAUDE_VERSION = '2.1.285';

/** Whether `version` is older than `least`, comparing the leading x.y.z numbers; an unreadable version is not older. */
export function olderThan(version: string, least: string) {
  const parse = (v: string) => /(\d+)\.(\d+)\.(\d+)/.exec(v)?.slice(1).map(Number);
  const have = parse(version);
  const need = parse(least);
  if (!have || !need) return false;
  for (let i = 0; i < 3; i++) if (have[i] !== need[i]) return have[i] < need[i];
  return false;
}

/** What a control holds: a number is text while it is typed. `undefined` is an option Skillshare does not manage. */
export type Draft = string | boolean | string[] | undefined;
export type Drafts = Record<string, Draft>;

/** The shared options: a sensitive one never goes into config.yaml. */
export const shared = (options: PluginOption[]) => options.filter((o) => !o.sensitive);

const toDraft = ({ declared, multiple }: PluginOption): Draft =>
  declared === null
    ? undefined
    : Array.isArray(declared)
      ? [...declared]
      : typeof declared === 'number'
        ? String(declared)
        : // config.yaml may give a list option one value, which the backend accepts.
          multiple && typeof declared === 'string'
          ? [declared]
          : declared;

/** The drafts as loaded: the options config.yaml declares are managed. */
export const loadedDrafts = (options: PluginOption[]): Drafts =>
  Object.fromEntries(shared(options).map((o) => [o.key, toDraft(o)]));

/** What an unmanaged control shows: Claude Code's value, else the default, as the control's own type. */
export function effective(o: PluginOption): Exclude<Draft, undefined> {
  const pick = (v: unknown) => (v === null || v === undefined || v === '' ? o.default : v);
  const v = pick(o.current);
  if (o.type === 'boolean') return typeof v === 'boolean' ? v : false;
  if (o.multiple) {
    if (Array.isArray(v)) return v.map(String);
    return typeof v === 'string' && v
      ? v
          .split(',')
          .map((x) => x.trim())
          .filter(Boolean)
      : [];
  }
  if (typeof v !== 'string' && typeof v !== 'number') return '';
  const text = String(v);
  return o.choices && !o.choices.includes(text) ? '' : text;
}

/** Where an unmanaged option's shown value comes from. */
export const source = (o: PluginOption): 'claude' | 'default' | '' =>
  o.current !== null && o.current !== undefined && o.current !== ''
    ? 'claude'
    : o.default !== undefined && o.default !== null
      ? 'default'
      : '';

/** The value Skillshare would manage; a blank text or number is not a value. */
export const managed = (d: Draft) => (d === undefined || d === '' ? undefined : d);

/** Why a value cannot be saved: 'number' for text that is no number, 'range' for one outside min and max. */
export function problem(o: PluginOption, d: Draft): '' | 'number' | 'range' {
  const v = managed(d);
  if (o.type !== 'number' || typeof v !== 'string') return '';
  const n = Number(v);
  if (!Number.isFinite(n)) return 'number';
  if ((o.min !== undefined && n < o.min) || (o.max !== undefined && n > o.max)) return 'range';
  return '';
}

/** Whether a draft still says what it started as. Unmanaging an empty string config.yaml declares is a change. */
export const same = (draft: Draft, start: Draft) =>
  !(draft === undefined && start === '') &&
  JSON.stringify(managed(draft)) === JSON.stringify(managed(start));

/** The values the request sends: only the managed options, numbers as numbers. */
export function payload(options: PluginOption[], drafts: Drafts) {
  const out: Record<string, unknown> = {};
  for (const o of shared(options)) {
    const v = managed(drafts[o.key]);
    if (v !== undefined) out[o.key] = o.type === 'number' ? Number(v) : v;
    // A blank is no value, except the empty string config.yaml already holds and nobody touched.
    else if (o.declared === '' && drafts[o.key] === '') out[o.key] = '';
  }
  return out;
}

/** Add a tag to a list, ignoring blanks and duplicates. */
export const addTag = (list: string[], text: string) => {
  const tag = text.trim();
  return tag && !list.includes(tag) ? [...list, tag] : list;
};

/** A value as text, for comparing what config.yaml holds with what Claude Code holds. */
export const text = (v: unknown) => (Array.isArray(v) ? v.join(', ') : String(v));
