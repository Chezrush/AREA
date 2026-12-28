import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Disclosure } from './Disclosure';

afterEach(cleanup);

describe('Disclosure', () => {
  it('opens its content from a button that says whether it is open', () => {
    render(<Disclosure title="Technical details">quota exceeded</Disclosure>);
    const button = screen.getByRole('button', { name: 'Technical details' });
    expect(button.getAttribute('aria-expanded')).toBe('false');
    fireEvent.click(button);
    expect(button.getAttribute('aria-expanded')).toBe('true');
    expect(screen.getByText('quota exceeded')).toBeDefined();
  });

  it('tells when it opens, under a title of the level asked', () => {
    const onExpandedChange = vi.fn();
    render(
      <Disclosure title={<time>May 4</time>} level={2} onExpandedChange={onExpandedChange}>
        Steps
      </Disclosure>,
    );
    expect(screen.getByRole('heading', { level: 2, name: 'May 4' })).toBeDefined();
    fireEvent.click(screen.getByRole('button', { name: 'May 4' }));
    expect(onExpandedChange).toHaveBeenCalledExactlyOnceWith(true);
  });
});
