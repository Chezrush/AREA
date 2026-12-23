import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ValuePill } from './ValuePill';

afterEach(cleanup);

describe('ValuePill', () => {
  it('says in words that its value is missing', () => {
    render(<ValuePill label="Subject" error errorLabel="missing value" onPress={() => {}} />);
    expect(screen.getByRole('button', { name: /Subject\s*missing value/ })).toBeDefined();
  });
});
