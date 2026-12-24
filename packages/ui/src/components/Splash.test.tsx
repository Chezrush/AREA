import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Splash } from './Splash';

afterEach(cleanup);

describe('Splash', () => {
  it('announces the loading and never ends by itself', () => {
    vi.useFakeTimers();
    render(<Splash label="AREA, loading" />);
    expect(screen.getByRole('status').textContent).toBe('AREA, loading');
    vi.runAllTimers();
    expect(screen.getByRole('status')).toBeDefined();
    vi.useRealTimers();
  });

  it('calls back once the launch is over', () => {
    vi.useFakeTimers();
    const onDone = vi.fn();
    render(<Splash label="AREA" onDone={onDone} />);
    vi.advanceTimersByTime(3419);
    expect(onDone).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(onDone).toHaveBeenCalledOnce();
    vi.useRealTimers();
  });
});
