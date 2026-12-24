import { cleanup, render, screen } from '@testing-library/react';
import { Ban } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { FactList } from './FactList';

afterEach(cleanup);

describe('FactList', () => {
  it('lists one consequence per line', () => {
    render(<FactList facts={[{ icon: Ban, text: 'It cannot be undone.' }]} />);
    expect(screen.getByRole('listitem').textContent).toBe('It cannot be undone.');
  });
});
