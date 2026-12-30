import { useEffect, useState } from 'react';
import { useToast } from '../components/Toast';

interface EditableFileOptions<T> {
  // Writes the edited text, which started from base. Return false when nothing
  // was written so the edit stays unsaved.
  save: (value: string, base: T | undefined) => Promise<false | void>;
  // Keep the editor as it is when the fetched text is empty.
  skipEmpty?: boolean;
}

// useEditableFile holds the editor state for one server file: it loads the
// fetched text, tracks whether the edit differs from it, saves, and resets.
export function useEditableFile<T extends { raw?: string }>(
  data: T | undefined,
  { save, skipEmpty = false }: EditableFileOptions<T>,
) {
  const { toast } = useToast();
  const [value, setValue] = useState('');
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  // The fetched file the editor's text started from.
  const [base, setBase] = useState<T>();
  const original = base?.raw ?? '';

  // Newer fetched text waits while there are unsaved edits.
  useEffect(() => {
    if (data && data !== base && !dirty && (!skipEmpty || data.raw)) {
      setBase(data);
      setValue(data.raw ?? '');
      setDirty(false);
    }
  }, [data, base, dirty, skipEmpty]);

  // Returns whether the new text differs from the fetched file.
  const change = (next: string) => {
    setValue(next);
    const changed = next !== original;
    setDirty(changed);
    return changed;
  };

  // Shows what a save wrote, so the re-read that follows may replace it.
  const saved = (written: string) => {
    setValue(written);
    setDirty(false);
  };

  const handleSave = async () => {
    if (saving) return;
    setSaving(true);
    try {
      if ((await save(value, base)) === false) return;
      setDirty(false);
    } catch (e: unknown) {
      toast((e as Error).message, 'error');
    } finally {
      setSaving(false);
    }
  };

  const reset = () => {
    setValue(original);
    setDirty(false);
  };

  return { value, original, dirty, saving, change, saved, save: handleSave, reset };
}
