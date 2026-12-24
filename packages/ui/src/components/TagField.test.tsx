import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { TagField } from './TagField';

afterEach(cleanup);

const show = (values: string[] = ['a@x.fr']) => {
  const onChange = vi.fn();
  render(
    <TagField
      label="Addresses"
      values={values}
      onChange={onChange}
      removeLabel={(value) => `Remove ${value}`}
    />,
  );
  return onChange;
};

const input = () => screen.getByRole('textbox', { name: 'Addresses' });

describe('TagField', () => {
  it('adds what is typed with Enter or a comma, once', async () => {
    const onChange = show();
    await userEvent.type(input(), 'b@x.fr{Enter}');
    expect(onChange).toHaveBeenLastCalledWith(['a@x.fr', 'b@x.fr']);
    await userEvent.type(input(), 'c@x.fr,');
    expect(onChange).toHaveBeenLastCalledWith(['a@x.fr', 'c@x.fr']);
    onChange.mockClear();
    await userEvent.type(input(), 'a@x.fr{Enter}');
    expect(onChange).not.toHaveBeenCalled();
  });

  it('removes a value with its button, or the last one with Backspace', async () => {
    const onChange = show(['a@x.fr', 'b@x.fr']);
    await userEvent.click(screen.getByRole('button', { name: 'Remove a@x.fr' }));
    expect(onChange).toHaveBeenLastCalledWith(['b@x.fr']);
    await userEvent.type(input(), '{Backspace}');
    expect(onChange).toHaveBeenLastCalledWith(['a@x.fr']);
  });

  it('gives the focus to the input once a value is removed', async () => {
    show(['a@x.fr', 'b@x.fr']);
    await userEvent.click(screen.getByRole('button', { name: 'Remove a@x.fr' }));
    expect(document.activeElement).toBe(input());
  });

  it('splits a pasted list with one value per line', async () => {
    const onChange = show();
    await userEvent.click(input());
    await userEvent.paste('b@x.fr\nc@x.fr');
    expect(onChange).toHaveBeenLastCalledWith(['a@x.fr', 'b@x.fr', 'c@x.fr']);
  });
});
