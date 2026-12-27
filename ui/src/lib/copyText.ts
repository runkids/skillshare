/**
 * Copies text. Browsers offer navigator.clipboard only over HTTPS or on localhost,
 * so a dashboard opened by its network address goes through the copy command instead.
 */
export async function copyText(text: string): Promise<void> {
  if (navigator.clipboard) return navigator.clipboard.writeText(text);
  // Safari copies only with something selected. A span takes no focus, so an open dialog keeps it.
  const span = document.createElement('span');
  span.textContent = text;
  span.style.cssText = 'position:fixed;top:0;opacity:0;white-space:pre;user-select:text';
  const onCopy = (e: ClipboardEvent) => {
    e.preventDefault();
    e.stopImmediatePropagation();
    e.clipboardData?.setData('text/plain', text);
  };
  document.body.append(span);
  document.addEventListener('copy', onCopy, true);
  try {
    getSelection()?.selectAllChildren(span);
    if (!document.execCommand('copy')) throw new Error('The browser refused to copy');
  } finally {
    getSelection()?.removeAllRanges();
    document.removeEventListener('copy', onCopy, true);
    span.remove();
  }
}
