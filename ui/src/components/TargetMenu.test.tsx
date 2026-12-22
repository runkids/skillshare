import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SkillContextMenu, type ContextMenuItem } from './TargetMenu';

function renderMenu(items: ContextMenuItem[], onClose = vi.fn()) {
  render(<SkillContextMenu open anchorPoint={{ x: 0, y: 0 }} items={items} onClose={onClose} />);
  return onClose;
}

describe('SkillContextMenu', () => {
  afterEach(cleanup);

  it('focuses the first item and picks it with Enter', async () => {
    const onSelect = vi.fn();
    const onClose = renderMenu([{ key: 'a', label: 'Install', onSelect }]);

    expect(document.activeElement).toBe(screen.getByRole('menuitem', { name: 'Install' }));
    await userEvent.keyboard('{Enter}');

    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalled();
  });

  it('moves between items with the arrow keys', async () => {
    renderMenu([
      { key: 'a', label: 'Install', onSelect: vi.fn() },
      { key: 'b', label: 'New skill', onSelect: vi.fn() },
    ]);

    await userEvent.keyboard('{ArrowDown}');
    expect(document.activeElement).toBe(screen.getByRole('menuitem', { name: 'New skill' }));
    await userEvent.keyboard('{ArrowDown}');
    expect(document.activeElement).toBe(screen.getByRole('menuitem', { name: 'Install' }));
  });

  it('picks an item once for a mouse click', async () => {
    const onSelect = vi.fn();
    renderMenu([{ key: 'a', label: 'Install', onSelect }]);

    await userEvent.click(screen.getByRole('menuitem', { name: 'Install' }));

    expect(onSelect).toHaveBeenCalledTimes(1);
  });

  it('announces an on/off item as a checked checkbox', () => {
    renderMenu([{ key: 'force', label: 'Force', checked: true, onSelect: vi.fn() }]);

    const item = screen.getByRole('menuitemcheckbox', { name: 'Force' });
    expect(item.getAttribute('aria-checked')).toBe('true');
  });
});
