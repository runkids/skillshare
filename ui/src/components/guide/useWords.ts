import { useCallback } from 'react';
import { useT, type TranslationParams } from '../../i18n';

const RIGHT_TO_LEFT = /[\u0590-\u08ff]/;

/**
 * `t` for what is drawn on the stage. The stage runs from left to right in every language, so a text
 * that runs the other way is set apart: otherwise the English names in it change places.
 */
export function useWords() {
  const t = useT();
  return useCallback(
    (key: string, params?: TranslationParams) => {
      const text = t(key, params);
      return RIGHT_TO_LEFT.test(text) ? `\u2067${text}\u2069` : text;
    },
    [t],
  );
}
