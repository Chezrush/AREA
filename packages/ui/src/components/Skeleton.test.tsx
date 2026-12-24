import { cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Skeleton } from './Skeleton';

afterEach(cleanup);

describe('Skeleton', () => {
  it('draws the rows asked and hides them from assistive technologies', () => {
    const { container } = render(<Skeleton rows={3} height="row" />);
    const root = container.firstElementChild;
    expect(root?.getAttribute('aria-hidden')).toBe('true');
    expect(root?.children).toHaveLength(3);
  });

  it('draws whole lines of a list', () => {
    const { container } = render(<Skeleton rows={2} height="item" />);
    const root = container.firstElementChild;
    expect(root?.children).toHaveLength(2);
    expect(root?.firstElementChild?.children).toHaveLength(3);
  });
});
