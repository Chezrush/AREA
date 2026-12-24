import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { SegmentedControl } from './SegmentedControl';

const options = [
  { id: 'light', label: 'Light' },
  { id: 'dark', label: 'Dark' },
];

describe('SegmentedControl', () => {
  it('keeps one segment chosen', async () => {
    const onChange = jest.fn();
    await render(
      <SegmentedControl label="Theme" options={options} selected={['light']} onChange={onChange} />,
    );
    await fireEvent.press(screen.getByRole('radio', { name: 'Light' }));
    expect(onChange).not.toHaveBeenCalled();
    await fireEvent.press(screen.getByRole('radio', { name: 'Dark' }));
    expect(onChange).toHaveBeenCalledWith(['dark']);
  });

  it('adds and removes filters', async () => {
    const onChange = jest.fn();
    await render(
      <SegmentedControl
        label="Theme"
        options={options}
        selected={['light']}
        onChange={onChange}
        isMultiple
      />,
    );
    await fireEvent.press(screen.getByRole('togglebutton', { name: 'Dark' }));
    expect(onChange).toHaveBeenLastCalledWith(['light', 'dark']);
    await fireEvent.press(screen.getByRole('togglebutton', { name: 'Light' }));
    expect(onChange).toHaveBeenLastCalledWith([]);
  });
});
