/**
 * Pages load their code when they are first opened, from files named after their content. An update
 * replaces those files, so a tab from before it asks for one that is gone. Loading the whole page
 * again gets the current names.
 */
const RELOADED = 'skillshare.reloadedBuild';
const failures = new WeakSet<object>();

// Browsers word this error differently, and Vite says which one it is.
window.addEventListener('vite:preloadError', ({ payload }) => failures.add(payload));

/** Whether the error is code that could not be loaded, and not a mistake in it. */
export const isLoadFailure = (error: unknown) =>
  typeof error === 'object' && error !== null && failures.has(error);

/** The build this tab runs, by the name of its first script. */
const build = () => document.querySelector<HTMLScriptElement>('script[type="module"]')?.src ?? '';

/** Each build gets one reload by itself. If that did not help, another would not either. */
export function canReload(): boolean {
  try {
    return sessionStorage.getItem(RELOADED) !== build();
  } catch {
    // Nothing would remember it, so it could go on forever.
    return false;
  }
}

/**
 * Uses up the one reload of this build. False when the page would not come back, as with a server
 * that has stopped: the browser's own error page would take the place of this one.
 */
export async function reloadOnce(reload = () => window.location.reload()): Promise<boolean> {
  try {
    // Not a GET: the service worker would answer that from its cache when the server is down.
    const page = await fetch(window.location.href, {
      method: 'HEAD',
      cache: 'no-store',
      signal: AbortSignal.timeout(2000),
    });
    if (!page.ok) return false;
    sessionStorage.setItem(RELOADED, build());
  } catch {
    return false;
  }
  reload();
  return true;
}
