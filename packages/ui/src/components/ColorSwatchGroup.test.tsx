import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ColorSwatchGroup } from './ColorSwatchGroup';

afterEach(cleanup);

describe('ColorSwatchGroup', () => {
  it('is a named radio group that reports the chosen colour', async () => {
    const onChange = vi.fn();
    render(
      <ColorSwatchGroup
        label="Colour"
        value="curacao"
        onChange={onChange}
        swatches={[
          { id: 'mandarine', label: 'Mandarin' },
          { id: 'curacao', label: 'Curaçao' },
        ]}
      />,
    );
    expect(screen.getByRole('radiogroup', { name: 'Colour' })).toBeDefined();
    expect(screen.getByRole<HTMLInputElement>('radio', { name: 'Curaçao' }).checked).toBe(true);
    await userEvent.click(screen.getByRole('radio', { name: 'Mandarin' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('mandarine');
  });
});
