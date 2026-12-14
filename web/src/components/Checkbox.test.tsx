import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { Checkbox } from './Checkbox';

function Example() {
  const [isSelected, setIsSelected] = useState(false);
  return (
    <Checkbox isSelected={isSelected} onChange={setIsSelected}>
      Ping everyone
    </Checkbox>
  );
}

describe('Checkbox', () => {
  it('is named by its label, and is ticked with the mouse or the keyboard', async () => {
    const user = userEvent.setup();
    render(<Example />);
    const box = screen.getByRole('checkbox', { name: 'Ping everyone' });
    expect(box).not.toBeChecked();

    await user.click(screen.getByText('Ping everyone'));
    expect(box).toBeChecked();

    box.focus();
    await user.keyboard(' ');
    expect(box).not.toBeChecked();
  });
});
