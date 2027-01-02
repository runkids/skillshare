import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import {
  applyUrlLocaleParam,
  getInitialLocale,
  isRightToLeft,
  LOCALE_STORAGE_KEY,
  translate,
  type Locale,
  type TranslationParams,
} from './locales';
import { postToApp } from '../lib/embeddingApp';

interface I18nContextValue {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: string, params?: TranslationParams, fallback?: string) => string;
}

applyUrlLocaleParam();

const I18nContext = createContext<I18nContextValue | null>(null);

/** Set before the render, not after it: `isolatedPath` reads the direction while rendering. */
const applyToPage = (locale: Locale) => {
  document.documentElement.lang = locale;
  document.documentElement.dir = isRightToLeft(locale) ? 'rtl' : 'ltr';
  return locale;
};

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(() => applyToPage(getInitialLocale()));

  const setLocale = useCallback((nextLocale: Locale) => {
    setLocaleState(applyToPage(nextLocale));
    try {
      localStorage.setItem(LOCALE_STORAGE_KEY, nextLocale);
    } catch {
      // Locale switching should still work when storage is unavailable.
    }
    // An embedding app (the desktop shell) keeps the choice, since this frame's storage may not last.
    postToApp({ type: 'locale-change', locale: nextLocale });
  }, []);

  const t = useCallback(
    (key: string, params?: TranslationParams, fallback?: string) =>
      translate(locale, key, params, fallback),
    [locale],
  );

  const value = useMemo<I18nContextValue>(() => ({ locale, setLocale, t }), [locale, setLocale, t]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const value = useContext(I18nContext);
  if (!value) {
    throw new Error('useI18n must be used within I18nProvider');
  }
  return value;
}

export function useT() {
  return useI18n().t;
}
