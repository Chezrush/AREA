import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { TextField } from './TextField';

describe('TextField', () => {
  it('is named by its visible label and described by its help', () => {
    render(<TextField label="Password" description="At least 12 characters" type="password" />);

    const input = screen.getByLabelText('Password');
    expect(input).toHaveAttribute('type', 'password');
    expect(input).toHaveAccessibleDescription('At least 12 characters');
    expect(input).not.toBeInvalid();
  });

  it('links the error to the field and keeps the help', () => {
    render(<TextField label="Password" description="At least 12 characters" error="Too short" />);

    const input = screen.getByRole('textbox', { name: 'Password' });
    expect(input).toBeInvalid();
    expect(input).toHaveAccessibleDescription(/At least 12 characters/);
    expect(input).toHaveAccessibleDescription(/Too short/);
  });

  it('is valid again when the error goes away', () => {
    const { rerender } = render(<TextField label="Email" error="Unknown format" />);
    rerender(<TextField label="Email" />);

    expect(screen.getByRole('textbox', { name: 'Email' })).not.toBeInvalid();
    expect(screen.queryByText(/Unknown format/)).not.toBeInTheDocument();
  });

  it('gives the typed value, its autocomplete hint and its input element', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const inputRef = createRef<HTMLInputElement>();
    render(
      <TextField label="Email" autoComplete="email" inputRef={inputRef} onChange={onChange} />,
    );

    const input = screen.getByRole('textbox', { name: 'Email' });
    await user.type(input, 'a@b.c');

    expect(onChange).toHaveBeenLastCalledWith('a@b.c');
    expect(input).toHaveAttribute('autocomplete', 'email');
    expect(inputRef.current).toBe(input);
  });

  it('gives its input element with several lines too', () => {
    const inputRef = createRef<HTMLInputElement | HTMLTextAreaElement>();
    render(<TextField label="Message" isMultiline inputRef={inputRef} />);

    expect(inputRef.current).toBe(screen.getByRole('textbox', { name: 'Message' }));
  });
});
