import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Tooltip from './Tooltip';
import TruncateTip from './TruncateTip';

describe('TruncateTip', () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it('shows a cut-off description in the app tooltip instead of the browser title', () => {
    vi.useFakeTimers();
    render(
      <>
        <TruncateTip />
        <span className="ss-desc" title="Rewrite AI-sounding text">
          Rewrite AI-sounding text
        </span>
      </>,
    );
    const desc = screen.getByText('Rewrite AI-sounding text');
    Object.defineProperty(desc, 'scrollWidth', { value: 200 });
    Object.defineProperty(desc, 'clientWidth', { value: 100 });

    fireEvent.mouseOver(desc);
    act(() => {
      vi.advanceTimersByTime(300);
    });

    expect(screen.getByRole('tooltip').textContent).toBe('Rewrite AI-sounding text');
  });

  it('follows the cursor while it moves over the text', () => {
    vi.useFakeTimers();
    render(
      <>
        <TruncateTip />
        <span className="truncate">A long skill name</span>
      </>,
    );
    const name = screen.getByText('A long skill name');
    Object.defineProperty(name, 'scrollWidth', { value: 200 });
    Object.defineProperty(name, 'clientWidth', { value: 100 });

    fireEvent.mouseOver(name, { clientX: 100, clientY: 50 });
    act(() => {
      vi.advanceTimersByTime(300);
    });
    fireEvent.mouseMove(name, { clientX: 300, clientY: 80 });
    act(() => {
      vi.advanceTimersByTime(20);
    });

    expect(screen.getByRole('tooltip').style.left).toBe('312px');
  });

  it('keeps the browser title off after a scroll closes the tip', () => {
    vi.useFakeTimers();
    render(
      <>
        <TruncateTip />
        <span className="ss-desc" title="Team notes demo">
          Team notes demo
        </span>
      </>,
    );
    const desc = screen.getByText('Team notes demo');
    Object.defineProperty(desc, 'scrollWidth', { value: 200 });
    Object.defineProperty(desc, 'clientWidth', { value: 100 });

    fireEvent.mouseOver(desc);
    act(() => {
      vi.advanceTimersByTime(300);
    });
    fireEvent.scroll(window);

    expect(desc.hasAttribute('title')).toBe(false);
  });

  it('leaves text inside a Tooltip to that tooltip', () => {
    vi.useFakeTimers();
    render(
      <>
        <TruncateTip />
        <Tooltip block content="A hooks reason that is long">
          <span className="block truncate">A hooks reason that is long</span>
        </Tooltip>
      </>,
    );
    const reason = screen.getByText('A hooks reason that is long');
    Object.defineProperty(reason, 'scrollWidth', { value: 200 });
    Object.defineProperty(reason, 'clientWidth', { value: 100 });

    fireEvent.mouseOver(reason);
    act(() => {
      vi.advanceTimersByTime(300);
    });

    expect(screen.getAllByRole('tooltip')).toHaveLength(1);
  });
});
