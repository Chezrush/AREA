import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { TextField } from './TextField';

afterEach(cleanup);

describe('TextField', () => {
  it('reports what is typed', async () => {
    const onChange = vi.fn();
    render(<TextField label="Email" onChange={onChange} />);
    await userEvent.type(screen.getByRole('textbox', { name: 'Email' }), 'a');
    expect(onChange).toHaveBeenLastCalledWith('a');
  });

  it('ties the hint and the error to the input', () => {
    render(<TextField label="Email" hint="Work address" error="Add an @" />);
    const input = screen.getByRole('textbox', { name: 'Email' });
    const described = (input.getAttribute('aria-describedby') ?? '')
      .split(' ')
      .map((id) => document.getElementById(id)?.textContent);
    expect(input.getAttribute('aria-invalid')).toBe('true');
    expect(described).toEqual(expect.arrayContaining(['Work address', 'Add an @']));
  });

  it('is a text area when multiline', () => {
    render(<TextField label="Message" isMultiline />);
    expect(screen.getByRole('textbox', { name: 'Message' }).tagName).toBe('TEXTAREA');
  });

  it('puts a control on the label line without changing the name of the input', () => {
    render(<TextField label="Subject" labelAction={<button type="button">Insert</button>} />);
    expect(screen.getByRole('textbox', { name: 'Subject' })).toBeDefined();
    expect(screen.getByRole('button', { name: 'Insert' })).toBeDefined();
  });
});

describe('TextField with a hidden label', () => {
  it('keeps its name', () => {
    render(<TextField label="Store address" isLabelHidden />);
    expect(screen.getByRole('textbox', { name: 'Store address' })).toBeDefined();
    expect(screen.getByText('Store address').className).toContain('sr-only');
  });

  it('gives access to the field and says which keyboard fits', () => {
    const field = createRef<HTMLInputElement>();
    render(<TextField label="Hour" inputRef={field} inputMode="numeric" />);
    expect(field.current).toBe(screen.getByRole('textbox', { name: 'Hour' }));
    expect(field.current?.inputMode).toBe('numeric');
  });
});
