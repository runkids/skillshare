// Keep target keys intact for links, configuration and CLI snippets.
export function targetDisplay(name: string) {
  return name.replace(/(^|@)pi-roam$/, '$1Pi Roam');
}
