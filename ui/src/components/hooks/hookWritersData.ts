import type { HookExternalRule } from '../../api/hooks';
import { uniq } from '../../lib/uniq';
import { rulePattern } from './hooksExternal';
import { ruleName } from './hooksBoardData';
import type { HookOwner, ModelHook } from './hooksModel';

/** A program that wrote hooks, or one only a blocked rule still names. */
export interface Writer {
  id: string;
  name: string;
  owner?: HookOwner;
  hooks: ModelHook[];
  rules?: HookExternalRule[];
  blocked?: HookExternalRule[];
}

export function writers(owners: HookOwner[], blocked: HookExternalRule[]): Writer[] {
  const list: Writer[] = owners
    .filter((o) => !o.mine && !o.other)
    .map((o) => ({
      id: o.id,
      name: o.name,
      owner: o,
      hooks: o.hooks,
      rules: o.rules,
      blocked: o.blocked,
    }));
  const named = new Set(
    list.flatMap((w) =>
      w.hooks.flatMap((h) => (h.native?.blocked ? [rulePattern(h.native.blocked)] : [])),
    ),
  );
  for (const rule of blocked)
    if (!named.has(rulePattern(rule)))
      list.push({
        id: `rule:${rulePattern(rule)}`,
        name: ruleName(rule),
        hooks: [],
        rules: [rule],
        blocked: [rule],
      });
  return list;
}

export interface Sighting {
  writer: Writer;
  time: string;
  hooks: ModelHook[];
}

/** When Skillshare first saw what each program wrote, newest first. It keeps no other history. */
export function sightings(list: Writer[]): Sighting[] {
  return list
    .flatMap((writer) =>
      uniq(writer.hooks.flatMap((h) => h.native?.firstSeen ?? [])).map((time) => ({
        writer,
        time,
        hooks: writer.hooks.filter((h) => h.native?.firstSeen === time),
      })),
    )
    .sort((a, b) => b.time.localeCompare(a.time));
}
