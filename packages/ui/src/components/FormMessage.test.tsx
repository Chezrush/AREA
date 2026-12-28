import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { FormMessage } from './FormMessage';

afterEach(cleanup);

describe('FormMessage', () => {
  it('interrupts for an error and not for a success', () => {
    render(
      <>
        <FormMessage>Wrong password</FormMessage>
        <FormMessage kind="success">Saved</FormMessage>
      </>,
    );
    expect(screen.getByRole('alert').textContent).toBe('Wrong password');
    expect(screen.getByRole('status').textContent).toBe('Saved');
  });

  it('leaves the announcement to the region around it', () => {
    render(
      <FormMessage kind="success" isAnnounced={false}>
        Saved
      </FormMessage>,
    );
    expect(screen.getByText('Saved')).toBeDefined();
    expect(screen.queryByRole('status')).toBeNull();
  });
});
