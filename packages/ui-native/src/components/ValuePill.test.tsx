import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { ValuePill } from './ValuePill';

describe('ValuePill', () => {
  it('reads that a value is missing', async () => {
    await render(<ValuePill label="Link" error errorLabel="missing value" />);
    expect(screen.getByLabelText('Link, missing value')).toBeTruthy();
  });

  it('is a button when pressable', async () => {
    const onPress = jest.fn();
    await render(<ValuePill label="Subject" size="pick" onPress={onPress} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Subject' }));
    expect(onPress).toHaveBeenCalled();
  });
});
