import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Switch } from './Switch';

describe('Switch', () => {
  it('is a named switch that turns on and off', async () => {
    const onChange = jest.fn();
    await render(<Switch label="Enable" onChange={onChange} />);
    const control = screen.getByRole('switch', { name: 'Enable' });
    expect(control).not.toBeChecked();
    await fireEvent.press(control);
    expect(onChange).toHaveBeenCalledWith(true);
    expect(control).toBeChecked();
  });

  it('does not move when disabled', async () => {
    const onChange = jest.fn();
    await render(<Switch label="Enable" isDisabled onChange={onChange} />);
    await fireEvent.press(screen.getByRole('switch', { name: 'Enable' }));
    expect(onChange).not.toHaveBeenCalled();
  });
});
