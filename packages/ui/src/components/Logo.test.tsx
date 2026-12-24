import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Logo } from './Logo';

afterEach(cleanup);

describe('Logo', () => {
  it('is named after the product, as a word or a mark', () => {
    const { container } = render(<Logo />);
    expect(screen.getByRole('img', { name: 'AREA' })).toBeDefined();
    expect(container.querySelectorAll('path')).toHaveLength(1);
    cleanup();
    const mark = render(<Logo variant="mark" />);
    expect(mark.container.querySelectorAll('path')).toHaveLength(2);
  });
});
