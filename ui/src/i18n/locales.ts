import en from './locales/en.json';
import zhTW from './locales/zh-TW.json';
import zhCN from './locales/zh-CN.json';
import ja from './locales/ja.json';
import ko from './locales/ko.json';
import es from './locales/es.json';
import fr from './locales/fr.json';
import de from './locales/de.json';
import fa from './locales/fa.json';
import ptBR from './locales/pt-BR.json';
import id from './locales/id.json';
import vi from './locales/vi.json';

export const DEFAULT_LOCALE = 'en';
export const LOCALE_STORAGE_KEY = 'skillshare:locale';

export const supportedLocales = [
  { code: 'en', nativeName: 'English' },
  { code: 'zh-TW', nativeName: '繁體中文' },
  { code: 'zh-CN', nativeName: '简体中文' },
  { code: 'ja', nativeName: '日本語' },
  { code: 'ko', nativeName: '한국어' },
  { code: 'es', nativeName: 'Español' },
  { code: 'fr', nativeName: 'Français' },
  { code: 'de', nativeName: 'Deutsch' },
  { code: 'fa', nativeName: 'فارسی', dir: 'rtl' },
  { code: 'pt-BR', nativeName: 'Português (BR)' },
  { code: 'id', nativeName: 'Bahasa Indonesia' },
  { code: 'vi', nativeName: 'Tiếng Việt' },
] as const;

export type Locale = (typeof supportedLocales)[number]['code'];
export type Messages = Record<string, string>;
export type TranslationParams = Record<string, string | number | boolean | null | undefined>;

export const messagesByLocale: Record<Locale, Messages> = {
  en,
  'zh-TW': zhTW,
  'zh-CN': zhCN,
  ja,
  ko,
  es,
  fr,
  de,
  fa,
  'pt-BR': ptBR,
  id,
  vi,
};

export const supportedLocaleCodes = supportedLocales.map((locale) => locale.code);

export function isLocale(value: string | null | undefined): value is Locale {
  return supportedLocaleCodes.includes(value as Locale);
}

export function normalizeLocale(value: string | null | undefined): Locale | null {
  if (!value) return null;
  const canonical = value.trim().replace('_', '-');
  if (isLocale(canonical)) return canonical;

  const lower = canonical.toLowerCase();
  if (lower === 'zh' || lower.startsWith('zh-hans') || lower === 'zh-cn' || lower === 'zh-sg') {
    return 'zh-CN';
  }
  if (lower.startsWith('zh-hant') || lower === 'zh-tw' || lower === 'zh-hk' || lower === 'zh-mo') {
    return 'zh-TW';
  }
  if (lower === 'pt-br') return 'pt-BR';

  const base = lower.split('-')[0];
  if (isLocale(base)) return base;
  return null;
}

export function detectBrowserLocale(languages: readonly string[] | undefined): Locale {
  for (const language of languages ?? []) {
    const locale = normalizeLocale(language);
    if (locale) return locale;
  }
  return DEFAULT_LOCALE;
}

/** The `?lang=` URL parameter, which an embedding app uses to carry the user's choice. */
export const LOCALE_URL_PARAM = 'lang';

// The locale `?lang=` asked for, for when storage cannot keep it.
let urlLocale: Locale | null = null;

/**
 * Save the locale `?lang=` asks for, then drop the parameter from the address (runs once on load).
 * The desktop app embeds this UI in an iframe whose storage WebKit does not keep between launches,
 * so it remembers the choice itself and passes it back in the URL. Left in the address, the
 * parameter would come back on a reload inside the frame and undo a language picked since.
 */
export function applyUrlLocaleParam(): void {
  const url = new URL(window.location.href);
  if (!url.searchParams.has(LOCALE_URL_PARAM)) return;
  const locale = normalizeLocale(url.searchParams.get(LOCALE_URL_PARAM));
  url.searchParams.delete(LOCALE_URL_PARAM);
  window.history.replaceState(window.history.state, '', url);
  if (!locale) return;
  urlLocale = locale;
  try {
    localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // The URL still decides the locale when storage is unavailable.
  }
}

/** The locale to start with: the saved choice, then the one `?lang=` gave, then the browser's. */
export function getInitialLocale(): Locale {
  try {
    const stored = localStorage.getItem(LOCALE_STORAGE_KEY);
    const storedLocale = normalizeLocale(stored);
    if (storedLocale) return storedLocale;
  } catch {
    // Ignore storage access failures and fall back to browser detection.
  }
  if (urlLocale) return urlLocale;
  return detectBrowserLocale(
    navigator.languages?.length ? navigator.languages : [navigator.language],
  );
}

export function interpolate(template: string, params?: TranslationParams): string {
  if (!params) return template;
  return template.replace(/\{([a-zA-Z0-9_.-]+)\}/g, (match, name: string) => {
    const value = params[name];
    return value === null || value === undefined ? match : String(value);
  });
}

/**
 * The key of the form of `key` that fits `count`: `key.one` for exactly 1, otherwise `key.other`.
 * Every locale defines both forms, and the same split is used for all of them.
 */
export function plural(key: string, count: number | undefined): string {
  return `${key}.${count === 1 ? 'one' : 'other'}`;
}

/** A local path: from the root, home, a dot, a shortened start or a Windows drive, or a folder ending in a separator. */
const LOCAL_PATH = /^(?:[~/\\]|\.{1,2}[\w\\/]|…[\\/]|[A-Za-z]:[\\/])|[\\/]$/;

/** A run of path characters written into a text, such as `.cursor/rules`, `{dir}/` or `https://`, that no letter touches. */
const PATH_RUN = /(?<![\p{L}\p{N}\u200c:_./~<>{}*-])[\w:./~<>{}*-]*[\w/>}*](?!\p{L})/gu;
/** One that starts or ends with a mark the sentence would move. */
const WRITTEN_PATH = /^\{root\}\/|^(?:~|\.{1,2})?\/.*[a-z]|^\.[a-z]|^~\/$|[a-z}:]\/+$/i;

export const isLocalPath = (text: string) => LOCAL_PATH.test(text);

export const isRightToLeft = (locale: Locale) =>
  supportedLocales.some((entry) => entry.code === locale && 'dir' in entry);

/**
 * In a right-to-left sentence the `~`, `/` or `.` a path starts with is drawn at its other end.
 * Invisible isolates (U+2066, U+2069) keep each path in one piece, also in toasts and labels,
 * which hold no markup. `withoutIsolates` takes them out of a text that is copied.
 */
const isolate = (path: string) => `\u2066${path}\u2069`;

const isolateWritten = (text: string) =>
  text.replace(PATH_RUN, (run) => (WRITTEN_PATH.test(run) ? isolate(run) : run));

/** A `t()` result cut around its marked paths, which are the odd entries, to show them as markup. */
export const pathParts = (text: string) => text.split(/\u2066([^\u2069]*)\u2069/);

/** A path for a string that puts it after translated words. */
export const isolatedPath = (path: string) =>
  document.documentElement.dir === 'rtl' ? isolate(path) : path;

const isolatePaths = (params: TranslationParams): TranslationParams =>
  Object.fromEntries(
    Object.entries(params).map(([name, value]) => [
      name,
      typeof value === 'string' && isLocalPath(value) ? isolate(value) : value,
    ]),
  );

export const withoutIsolates = (text: string) => text.replace(/[\u2066\u2069]/g, '');

export function translate(
  locale: Locale,
  key: string,
  params?: TranslationParams,
  fallback?: string,
): string {
  const template =
    messagesByLocale[locale][key] ?? messagesByLocale[DEFAULT_LOCALE][key] ?? fallback ?? key;
  if (!isRightToLeft(locale)) return interpolate(template, params);
  // A path that holds a parameter is one piece: its parameters get no marks of their own.
  const marked = params && isolatePaths(params);
  return pathParts(isolateWritten(template))
    .map((part, i) => (i % 2 ? isolate(interpolate(part, params)) : interpolate(part, marked)))
    .join('');
}
