import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { NumberedList } from './NumberedList';

afterEach(cleanup);

describe('NumberedList', () => {
  it('is an ordered list', () => {
    const { container } = render(
      <NumberedList
        items={[
          { id: 'a', title: 'Trigger', body: 'Starts' },
          { id: 'b', title: 'Reaction', body: 'Does' },
        ]}
      />,
    );
    expect(container.querySelector('ol')).not.toBeNull();
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
  });
});
