import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { User } from 'lucide-react-native';
import { ChoiceCardGroup } from './ChoiceCardGroup';

const choices = [
  { id: 'one', title: 'One', description: 'A single account.', icon: User },
  { id: 'no', title: 'None', description: '', icon: User, disabledReason: 'Not allowed.' },
];

describe('ChoiceCardGroup', () => {
  it('takes an allowed card and reads why another is not', async () => {
    const onChange = jest.fn();
    await render(<ChoiceCardGroup label="Who" choices={choices} onChange={onChange} />);
    const refused = screen.getByRole('radio', { name: 'None' });
    expect(refused).toBeDisabled();
    expect(refused.props.accessibilityHint).toBe('Not allowed.');
    await fireEvent.press(refused);
    await fireEvent.press(screen.getByRole('radio', { name: 'One' }));
    expect(onChange.mock.calls).toEqual([['one']]);
    expect(screen.getByRole('radio', { name: 'One' })).toBeChecked();
  });
});
