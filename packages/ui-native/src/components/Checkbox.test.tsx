import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Checkbox } from './Checkbox';

describe('Checkbox', () => {
  it('ticks and unticks', async () => {
    const onChange = jest.fn();
    await render(<Checkbox label="Accept" onChange={onChange} />);
    const box = screen.getByRole('checkbox', { name: 'Accept' });
    await fireEvent.press(box);
    expect(onChange).toHaveBeenLastCalledWith(true);
    expect(box).toBeChecked();
    await fireEvent.press(box);
    expect(onChange).toHaveBeenLastCalledWith(false);
  });

  it('says the error', async () => {
    await render(<Checkbox label="Accept" error="Accept to go on." />);
    expect(screen.getByText('Accept to go on.')).toBeOnTheScreen();
  });

  it('is partly checked when indeterminate', async () => {
    await render(<Checkbox label="All" isIndeterminate />);
    expect(screen.getByRole('checkbox', { name: 'All' })).toBePartiallyChecked();
  });
});
