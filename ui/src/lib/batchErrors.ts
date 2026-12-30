const MAX_NAMES = 5;

/** Joins the errors of a batch, naming the items that share a reason together. */
export function joinBatchErrors(errors: { name: string; error: string }[]): string {
  const byReason = new Map<string, string[]>();
  for (const { name, error } of errors) {
    byReason.set(error, [...(byReason.get(error) ?? []), name]);
  }
  return [...byReason]
    .map(([reason, names]) => {
      const more = names.length - MAX_NAMES;
      const shown = names.slice(0, MAX_NAMES).join(', ');
      return `${shown}${more > 0 ? ` +${more}` : ''}: ${reason}`;
    })
    .join('; ');
}
