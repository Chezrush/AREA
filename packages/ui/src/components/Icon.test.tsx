import { cleanup, render, screen } from '@testing-library/react';
import { Plus } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { Icon } from './Icon';
import { Spinner } from './Spinner';

afterEach(cleanup);

describe('Icon', () => {
  it('is hidden without a label and named with one', () => {
    const { container } = render(<Icon icon={Plus} />);
    expect(container.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
    cleanup();
    render(<Icon icon={Plus} label="Add" />);
    expect(screen.getByRole('img', { name: 'Add' })).toBeDefined();
  });
});

describe('Spinner', () => {
  it('announces what is being waited for', () => {
    render(<Spinner label="Loading" />);
    expect(screen.getByRole('progressbar', { name: 'Loading' })).toBeDefined();
  });
});
