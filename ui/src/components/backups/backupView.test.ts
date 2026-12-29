import { describe, expect, it } from 'vitest';
import type { FileBackupVersion } from '../../api/client';
import type { BackupItem } from './backupView';
import { filterItems, handoffName, reasonKey } from './backupView';

const version = (v: Partial<FileBackupVersion>): FileBackupVersion => ({
  id: 'x',
  kind: 'history',
  reason: '',
  time: '',
  size: 0,
  preview: '',
  ...v,
});

describe('backupView', () => {
  it("keeps one target's skills and agents folders under its filter", () => {
    const items: BackupItem[] = [
      { name: 'claude', target: 'claude', kind: 'skills' },
      { name: 'claude-agents', target: 'claude', kind: 'agents' },
      { name: 'claude-agents', target: 'claude-agents', kind: 'skills' },
    ];
    expect(filterItems(items, 'claude')).toEqual(items.slice(0, 2));
    expect(filterItems(items, 'agents')).toEqual([items[1]]);
  });

  it('names the handoff a file holds, on every system, and no other file', () => {
    const hash = 'a1'.repeat(32);
    expect(handoffName(`/state/skillshare/handoffs/${hash}/build-fix.md`)).toBe('build-fix');
    expect(handoffName(String.raw`C:\state\skillshare\handoffs\global\tidy.md`)).toBe('tidy');
    expect(handoffName('/work/handoffs/notes.md')).toBeUndefined();
    // A note of the user's own, in a folder that happens to be called this.
    expect(
      handoffName('/home/me/.config/skillshare/extras/memory/handoffs/global/plan.md'),
    ).toBeUndefined();
  });

  it('describes a version saved before reasons were recorded as a plain write', () => {
    expect(reasonKey(version({ reason: '' }))).toBe('backup.files.reason.write');
  });

  it('describes an origin that was no file as no file', () => {
    expect(reasonKey(version({ kind: 'origin', none: true }))).toBe('backup.files.origin.none');
  });
});
