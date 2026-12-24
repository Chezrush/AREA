import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { FlowChain } from './FlowChain';

describe('FlowChain', () => {
  const steps = [
    { id: 'a', mark: 'Gm' },
    { id: 'b', mark: 'Di' },
  ];
  const chain = () => screen.getByRole('img', { name: 'Gmail, then Discord' });
  const body = () => chain().querySelector('[data-part="body"]')?.getAttribute('d');
  const frames = vi.fn(() => 1);
  const reducedMotion = (matches: boolean) =>
    vi.stubGlobal('matchMedia', () => ({
      matches,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));

  beforeEach(() => {
    vi.stubGlobal('requestAnimationFrame', frames);
    vi.stubGlobal('cancelAnimationFrame', vi.fn());
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
    frames.mockClear();
  });

  it('is read as one sentence and marks the running step', () => {
    render(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={1} />);
    expect(chain().querySelector('[data-active]')?.textContent).toBe('Di');
  });

  it('animates only while a step runs', () => {
    const { rerender } = render(<FlowChain steps={steps} summary="Gmail, then Discord" />);
    expect(frames).not.toHaveBeenCalled();
    rerender(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={0} />);
    expect(frames).toHaveBeenCalled();
  });

  it('is rendered with the core of the running step', () => {
    render(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={0} />);
    expect(chain().querySelector('[data-part="core"]')?.getAttribute('d')).not.toBe('');
  });

  it('stays still when motion is reduced, already in its final state', () => {
    reducedMotion(true);
    render(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={0} />);
    expect(frames).not.toHaveBeenCalled();
    expect(body()).not.toBe('');
  });

  it('ignores a running index outside the chain, such as the -1 of findIndex', () => {
    const { rerender } = render(<FlowChain steps={steps} summary="Gmail, then Discord" />);
    const full = body();
    for (const activeIndex of [-1, 2]) {
      rerender(<FlowChain steps={steps} summary="Gmail, then Discord" activeIndex={activeIndex} />);
      expect(body()).toBe(full);
    }
    rerender(<FlowChain steps={steps} summary="Gmail, then Discord" reached={9} />);
    expect(body()).toBe(full);
    expect(frames).not.toHaveBeenCalled();
  });

  it('drains when paused', () => {
    render(<FlowChain steps={steps} summary="Gmail, then Discord" isOff />);
    expect(body()).toBe('');
    expect(chain().querySelectorAll('circle')).toHaveLength(2);
  });

  it('breaks a pair apart, and moves it only while it is connecting', () => {
    reducedMotion(false);
    const { rerender } = render(
      <FlowChain steps={steps} summary="Gmail, then Discord" isDisconnected />,
    );
    const apart = body();
    expect(frames).not.toHaveBeenCalled();
    rerender(<FlowChain steps={steps} summary="Gmail, then Discord" isDisconnected isConnecting />);
    expect(frames).toHaveBeenCalled();
    rerender(<FlowChain steps={steps} summary="Gmail, then Discord" isDisconnected={false} />);
    expect(body()).not.toBe(apart);
  });

  it('writes the names of the services on a poster chain only', () => {
    const steps = [{ id: 'gh', mark: 'Gh', name: 'GitHub' }];
    const { container, rerender } = render(<FlowChain steps={steps} summary="GitHub" />);
    expect(container.querySelector('tspan')).toBeNull();
    rerender(<FlowChain steps={steps} summary="GitHub" size="xl" />);
    expect(container.querySelector('tspan')?.textContent).toBe('GitHub');
  });
});
