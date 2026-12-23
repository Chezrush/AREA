import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Button } from './Button';
import { DisabledWithReason } from './DisabledWithReason';

afterEach(cleanup);

describe('DisabledWithReason', () => {
  it('describes the disabled control', () => {
    render(
      <DisabledWithReason reason="Connect Discord first">
        {(id) => <Button label="Enable" isDisabled aria-describedby={id} />}
      </DisabledWithReason>,
    );
    const id = screen.getByRole('button', { name: 'Enable' }).getAttribute('aria-describedby');
    expect(document.getElementById(id ?? '')?.textContent).toBe('Connect Discord first');
  });
});
