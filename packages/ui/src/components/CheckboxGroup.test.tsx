import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Checkbox } from './Checkbox';
import { CheckboxGroup } from './CheckboxGroup';

afterEach(cleanup);

describe('CheckboxGroup', () => {
  it('names the group and gives the ticked values', async () => {
    const onChange = vi.fn();
    render(
      <CheckboxGroup label="Roles" defaultValue={['ops']} onChange={onChange}>
        <Checkbox label="Ops" value="ops" />
        <Checkbox label="Support" value="support" />
      </CheckboxGroup>,
    );
    expect(screen.getByRole('group', { name: 'Roles' })).toBeDefined();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Support' }));
    expect(onChange).toHaveBeenCalledWith(['ops', 'support']);
  });
});
