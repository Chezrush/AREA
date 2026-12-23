import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { KeyValue } from './KeyValue';

afterEach(cleanup);

describe('KeyValue', () => {
  it('pairs each name with its value', () => {
    render(<KeyValue rows={[{ label: 'Status', value: 'Active' }]} />);
    expect(screen.getByRole('term').textContent).toBe('Status');
    expect(screen.getByRole('definition').textContent).toBe('Active');
  });
});
