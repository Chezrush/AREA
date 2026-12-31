import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { TextField } from './TextField';

describe('TextField', () => {
  it('is named by its label and reports what is typed', async () => {
    const onChange = jest.fn();
    await render(<TextField label="E-mail" type="email" onChange={onChange} />);
    await fireEvent.changeText(screen.getByLabelText('E-mail'), 'lea@example.org');
    expect(onChange).toHaveBeenCalledWith('lea@example.org');
  });

  it('sends the form from the return key', async () => {
    const onSubmit = jest.fn();
    await render(<TextField label="Password" onSubmit={onSubmit} returnKey="go" />);
    const input = screen.getByLabelText('Password');
    expect(input.props.returnKeyType).toBe('go');
    await fireEvent(input, 'submitEditing');
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('takes the focus and writes capitals for a code', async () => {
    await render(<TextField label="Code" autoCapitalize="characters" autoFocus />);
    expect(screen.getByLabelText('Code').props).toMatchObject({
      autoCapitalize: 'characters',
      autoCorrect: false,
      autoFocus: true,
    });
  });

  it('writes the error and gives it as the hint of the input', async () => {
    await render(<TextField label="Name" hint="Your name." error="Write your name." />);
    expect(screen.getByText('Write your name.')).toBeOnTheScreen();
    expect(screen.getByLabelText('Name').props.accessibilityHint).toBe('Write your name.');
  });

  it('hides a password and refuses input when disabled', async () => {
    await render(<TextField label="Password" type="password" isDisabled />);
    const input = screen.getByLabelText('Password');
    expect(input.props.secureTextEntry).toBe(true);
    expect(input.props.editable).toBe(false);
  });

  it('says in words that it is required', async () => {
    await render(<TextField label="Name" isRequired requiredLabel="required" />);
    expect(screen.getByText('required')).toBeOnTheScreen();
    expect(screen.getByLabelText('Name, required')).toBeOnTheScreen();
  });
});
