/** The list without repeats, in the order each first appears. */
export const uniq = <T>(list: T[]) => [...new Set(list)];
