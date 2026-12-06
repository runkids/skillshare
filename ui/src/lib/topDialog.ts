/** The dialog in front: dialogs open in portals at the end of the body, so the last is on top. */
export const topDialog = () => {
  const open = document.querySelectorAll('[role="dialog"][aria-modal="true"]');
  return open.length ? open[open.length - 1] : null;
};
