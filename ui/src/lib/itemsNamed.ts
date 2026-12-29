import type { Skill } from '../api/types/resources';

/** The items a check or update result named `name` is about. Results name an item by its path; an item
 * at that very path comes before one in a folder that only shares the name. */
export function itemsNamed(items: Skill[], name: string): Skill[] {
  const exact = items.filter((i) => i.relPath === name);
  return exact.length ? exact : items.filter((i) => i.name === name || i.flatName === name);
}
