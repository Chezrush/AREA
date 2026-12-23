import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { Button } from './Button';
import { Tooltip } from './Tooltip';

afterEach(cleanup);

describe('Tooltip', () => {
  it('describes the control focused with the keyboard', async () => {
    render(
      <Tooltip text="Ctrl S">
        <Button label="Save" />
      </Tooltip>,
    );
    await userEvent.tab();
    const id = screen.getByRole('button', { name: 'Save' }).getAttribute('aria-describedby');
    expect(document.getElementById(id ?? '')?.textContent).toBe('Ctrl S');
  });
});
