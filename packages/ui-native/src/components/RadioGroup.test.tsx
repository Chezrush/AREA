import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { RadioGroup } from './RadioGroup';

const options = [
  { id: 'light', label: 'Light' },
  { id: 'dark', label: 'Dark' },
];

describe('RadioGroup', () => {
  it('checks exactly the chosen option', async () => {
    const onChange = jest.fn();
    await render(
      <RadioGroup label="Theme" options={options} defaultValue="light" onChange={onChange} />,
    );
    await fireEvent.press(screen.getByRole('radio', { name: 'Dark' }));
    expect(onChange).toHaveBeenCalledWith('dark');
    expect(screen.getByRole('radio', { name: 'Dark' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Light' })).not.toBeChecked();
  });

  it('keeps its name when the label is not written', async () => {
    await render(
      <RadioGroup label="Theme" isLabelVisible={false} options={[{ id: 'a', label: 'Dark' }]} />,
    );
    expect(screen.queryByText('Theme')).toBeNull();
    expect(screen.getByLabelText('Theme')).toBeOnTheScreen();
  });
});
