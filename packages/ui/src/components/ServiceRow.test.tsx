import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ServiceRow } from './ServiceRow';

afterEach(cleanup);

describe('ServiceRow', () => {
  it('is a choice only when it can be pressed', async () => {
    const onPress = vi.fn();
    render(
      <>
        <ServiceRow mark={null} name="Gmail" />
        <ServiceRow mark={null} name="Discord" onPress={onPress} />
      </>,
    );
    expect(screen.getAllByRole('button')).toHaveLength(1);
    await userEvent.click(screen.getByRole('button', { name: 'Discord' }));
    expect(onPress).toHaveBeenCalledOnce();
  });
});
