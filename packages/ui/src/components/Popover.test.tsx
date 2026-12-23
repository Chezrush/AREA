import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { Button } from './Button';
import { Popover } from './Popover';

afterEach(cleanup);

describe('Popover', () => {
  it('opens a named panel from its trigger', async () => {
    render(
      <Popover label="Details" trigger={<Button label="More" />}>
        Content
      </Popover>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'More' }));
    expect(screen.getByRole('dialog', { name: 'Details' }).textContent).toBe('Content');
  });
});
