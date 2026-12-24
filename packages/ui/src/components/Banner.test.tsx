import { cleanup, render, screen } from '@testing-library/react';
import { Eye } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { Banner } from './Banner';

afterEach(cleanup);

describe('Banner', () => {
  it('is announced only when it appears on an open page', () => {
    const { rerender } = render(<Banner icon={Eye}>Read only.</Banner>);
    expect(screen.queryByRole('status')).toBeNull();
    rerender(
      <Banner icon={Eye} title="Note" isLive>
        Read only.
      </Banner>,
    );
    expect(screen.getByRole('status').textContent).toBe('Note Read only.');
  });

  it('gives its links and focus ring the ink of the syrup', () => {
    const { container } = render(
      <Banner icon={Eye} tone="mandarine">
        Read only.
      </Banner>,
    );
    expect(container.firstElementChild?.className).toContain('[--area-ink:var(--tone-ink)]');
  });
});
