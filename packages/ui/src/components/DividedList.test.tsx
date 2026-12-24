import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { DividedList, DividedRow } from './DividedList';

afterEach(cleanup);

describe('DividedList', () => {
  it('is a named list of lines with their title, detail, end and extra', () => {
    render(
      <DividedList label="Failures">
        <DividedRow title="Unregistered device" subtitle="Removed." trailing="160">
          <span>Extra</span>
        </DividedRow>
      </DividedList>,
    );
    expect(screen.getByRole('list', { name: 'Failures' })).toBeDefined();
    expect(screen.getByRole('listitem').textContent).toBe('Unregistered deviceRemoved.Extra160');
  });

  it('keeps the controls of a wrapping row after its text', () => {
    render(
      <DividedList>
        <DividedRow title="Store" trailing={<button type="button">Remove</button>} isWrapping />
      </DividedList>,
    );
    expect(screen.getByRole('listitem').textContent).toBe('StoreRemove');
  });
});
