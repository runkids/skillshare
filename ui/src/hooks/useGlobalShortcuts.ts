import { useEffect, useRef, useCallback, useState } from 'react';
import { useNavigate } from 'react-router-dom';

export interface ShortcutEntry {
  /** Translation key for the shortcuts modal */
  labelKey: string;
  /** Key(s) to display, e.g. "?" or "g d" */
  keys: string;
  /** Whether this is a modifier shortcut (Cmd/Ctrl+key) */
  modifier?: boolean;
}

/** Detect macOS for modifier key display */
export function isMacOS(): boolean {
  // navigator.userAgentData is modern but not universal
  if ('userAgentData' in navigator) {
    return (
      (navigator as { userAgentData?: { platform?: string } }).userAgentData?.platform === 'macOS'
    );
  }
  return /Mac|iPhone|iPad|iPod/.test(navigator.platform ?? '');
}

/** All registered global shortcuts for display in the help modal */
export const SHORTCUT_ENTRIES: ShortcutEntry[] = [
  { keys: '?', labelKey: 'shortcuts.openKeyboard' },
  { keys: '/', labelKey: 'shortcuts.focusSearch' },
  { keys: 'r', labelKey: 'shortcuts.refreshPage' },
  { keys: 'g d', labelKey: 'shortcuts.goToDashboard' },
  { keys: 'g s', labelKey: 'shortcuts.goToSkills' },
  { keys: 'g t', labelKey: 'shortcuts.goToTargets' },
  { keys: 'g l', labelKey: 'shortcuts.goToLog' },
  { keys: 'g a', labelKey: 'shortcuts.goToAudit' },
  { keys: 'g u', labelKey: 'shortcuts.goToUpdate' },
  { keys: 'Mod+S', labelKey: 'shortcuts.goToSync', modifier: true },
];

const NAV_MAP: Record<string, string> = {
  d: '/',
  s: '/skills',
  t: '/targets',
  l: '/log',
  a: '/audit',
  u: '/skills?tab=updates',
};

const CHORD_TIMEOUT = 500;

// Editors that save with Cmd/Ctrl+S claim it while mounted, so it saves there
// instead of going to Sync, and holding the modifier shows no Sync hint.
let saveClaims = 0;

/** Claims Cmd/Ctrl+S for a mounted editor; returns the release. */
export function claimSaveShortcut(): () => void {
  saveClaims++;
  let released = false;
  return () => {
    if (!released) saveClaims--;
    released = true;
  };
}

interface UseGlobalShortcutsOptions {
  onToggleHelp: () => void;
  onRefresh?: () => void;
  onNavigate?: (path: string) => void;
  /** Something covers the whole page, so nothing behind it may move */
  paused?: boolean;
}

export function useGlobalShortcuts({
  onToggleHelp,
  onRefresh,
  onNavigate,
  paused = false,
}: UseGlobalShortcutsOptions) {
  const defaultNavigate = useNavigate();
  const navigate = onNavigate ?? defaultNavigate;
  const pendingChordRef = useRef<string | null>(null);
  const chordTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [modifierHeld, setModifierHeld] = useState(false);
  const modifierTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const clearChord = useCallback(() => {
    pendingChordRef.current = null;
    if (chordTimerRef.current) {
      clearTimeout(chordTimerRef.current);
      chordTimerRef.current = null;
    }
  }, []);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      // --- Modifier shortcuts (Cmd/Ctrl+key) — check FIRST ---
      if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey) {
        const key = e.key.toLowerCase();
        if (key === 's') {
          // Let CodeMirror handle Cmd+S when focus is inside the editor (e.g., Config page save)
          if ((e.target as HTMLElement)?.closest('.cm-editor')) return;
          // An editor on the page saves with it (claimSaveShortcut).
          if (saveClaims > 0) return;
          e.preventDefault();
          // Reset modifier state immediately — macOS often swallows the
          // Meta keyup after a Cmd+key shortcut, leaving the HUD stuck.
          setModifierHeld(false);
          if (!paused) void navigate('/sync');
          return;
        }
        // All other modifier combos: let browser handle natively
        return;
      }

      if (paused) return;

      // Skip when focus is inside an input, textarea, or contenteditable
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
      if ((e.target as HTMLElement)?.isContentEditable) return;

      // Skip remaining modifier combos (Alt, Shift, etc.)
      if (e.metaKey || e.ctrlKey || e.altKey) return;

      const key = e.key;

      // Handle pending chord (g + second key)
      if (pendingChordRef.current === 'g') {
        clearChord();
        const path = NAV_MAP[key];
        if (path) {
          e.preventDefault();
          void navigate(path);
        }
        return;
      }

      switch (key) {
        case '?':
          e.preventDefault();
          onToggleHelp();
          break;
        case '/': {
          // Focus the first visible search input on the page
          const input = document.querySelector<HTMLInputElement>(
            'input[type="text"]:not([hidden])',
          );
          if (input) {
            e.preventDefault();
            input.focus();
          }
          break;
        }
        case 'r':
          if (onRefresh) {
            e.preventDefault();
            onRefresh();
          }
          break;
        case 'g':
          e.preventDefault();
          pendingChordRef.current = 'g';
          chordTimerRef.current = setTimeout(clearChord, CHORD_TIMEOUT);
          break;
      }
    };

    // Modifier held detection (for HUD overlay)
    const clearModifierTimer = () => {
      if (modifierTimerRef.current) {
        clearTimeout(modifierTimerRef.current);
        modifierTimerRef.current = null;
      }
    };

    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.key === 'Meta' || e.key === 'Control') && saveClaims === 0) {
        setModifierHeld(true);
        // Auto-dismiss after 2s in case keyup is never received
        clearModifierTimer();
        modifierTimerRef.current = setTimeout(() => setModifierHeld(false), 2000);
      }
    };

    const handleKeyUp = (e: KeyboardEvent) => {
      if (e.key === 'Meta' || e.key === 'Control') {
        clearModifierTimer();
        setModifierHeld(false);
      }
    };

    const handleBlur = () => {
      clearModifierTimer();
      setModifierHeld(false);
    };

    window.addEventListener('keydown', handler);
    window.addEventListener('keydown', handleKeyDown);
    window.addEventListener('keyup', handleKeyUp);
    window.addEventListener('blur', handleBlur);

    return () => {
      window.removeEventListener('keydown', handler);
      window.removeEventListener('keydown', handleKeyDown);
      window.removeEventListener('keyup', handleKeyUp);
      window.removeEventListener('blur', handleBlur);
      clearChord();
      clearModifierTimer();
    };
  }, [navigate, onToggleHelp, onRefresh, clearChord, paused]);

  return { modifierHeld };
}
