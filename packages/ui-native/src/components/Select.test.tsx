import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Select } from './Select';

const options = [
  { id: 'light', label: 'Light' },
  { id: 'dark', label: 'Dark' },
];

describe('Select', () => {
  it('opens the list, takes a choice and closes', async () => {
    const onChange = jest.fn();
    await render(
      <Select label="Theme" placeholder="Choose" options={options} onChange={onChange} />,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Theme' }));
    await fireEvent.press(screen.getByRole('radio', { name: 'Dark' }));
    expect(onChange).toHaveBeenCalledWith('dark');
    expect(screen.queryByRole('radio', { name: 'Dark' })).toBeNull();
    expect(screen.getByText('Dark')).toBeOnTheScreen();
  });

  it('can be closed without a choice', async () => {
    await render(
      <Select label="Theme" placeholder="Choose" options={options} cancelLabel="Cancel" />,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Theme' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('radio', { name: 'Dark' })).toBeNull();
    expect(screen.getByText('Choose')).toBeOnTheScreen();
  });
});
