import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import type { Params } from '@/features/builder/draft';
import { i18n } from '@/i18n/i18n';
import { ParamFields } from './ParamFields';

const schema = {
  type: 'object' as const,
  // The server sorts the properties by name: the order of the required ones is the one to keep.
  required: ['room', 'message', 'tone'],
  properties: {
    level: { type: 'string' as const, enum: ['low', 'high'] },
    message: { type: 'string' as const, maxLength: 2000 },
    room: { type: 'string' as const, label: { en: 'Room', fr: 'Pièce' }, maxLength: 40 },
    urgent: { type: 'boolean' as const, label: { en: 'Urgent', fr: 'Urgent' } },
    tone: { type: 'string' as const, enum: ['calm', 'loud'] },
    volume: { type: 'integer' as const, label: { en: 'Volume', fr: 'Volume' } },
    year: { type: 'integer' as const, minimum: 0 },
  },
};

const references = [
  { id: 'trigger', name: 'Trigger', options: [{ id: '{{ trigger.city }}', name: 'city' }] },
];

let values: Params;
function Example() {
  const [params, setParams] = useState<Params>({});
  values = params;
  return (
    <ParamFields
      schema={schema}
      values={params}
      references={references}
      errorOf={(name) => (name === 'tone' || name === 'room' ? `Wrong ${name}` : undefined)}
      onChange={(name, value) => setParams({ ...params, [name]: value })}
    />
  );
}

describe('ParamFields', () => {
  it('gives each declared type its field, and gets its value', async () => {
    const user = userEvent.setup();
    render(<Example />);

    await user.type(screen.getByRole('textbox', { name: 'Room' }), 'Kitchen');
    await user.type(screen.getByRole('textbox', { name: 'message' }), 'Line 1{Enter}Line 2');
    await user.type(screen.getByRole('textbox', { name: 'Volume (optional)' }), '11');
    await user.click(screen.getByRole('checkbox', { name: 'Urgent' }));
    await user.click(screen.getByRole('button', { name: /level \(optional\)/ }));
    await user.click(screen.getByRole('option', { name: 'high' }));

    expect(values).toEqual({
      room: 'Kitchen',
      message: 'Line 1\nLine 2',
      volume: '11',
      urgent: true,
      level: 'high',
    });
  });

  it('puts the required fields first, in the order of the catalogue', () => {
    render(<Example />);

    const fields = screen.getAllByRole('textbox');
    expect(fields.map((field) => field.getAttribute('aria-required'))).toEqual([
      'true',
      'true',
      null,
      null,
    ]);
    expect(fields[0]).toHaveAccessibleName('Room');
    expect(fields[1]).toHaveAccessibleName('message');
  });

  it('says that a list is required, and lets an optional one go back to no value', async () => {
    const user = userEvent.setup();
    render(<Example />);
    const optional = screen.getByRole('button', { name: /level \(optional\)/ });
    expect(screen.getByRole('button', { name: /tone/ })).toHaveAccessibleDescription(/Required/);
    expect(optional).not.toHaveAccessibleDescription();

    await user.click(optional);
    await user.click(screen.getByRole('option', { name: 'high' }));
    await user.click(optional);
    await user.click(screen.getByRole('option', { name: 'No value' }));

    expect(values).toEqual({ level: '' });
    expect(optional).toHaveTextContent('Choose a value');
  });

  it('shows the error of a field, and links it to this field only', () => {
    render(<Example />);

    const room = screen.getByRole('textbox', { name: 'Room' });
    expect(room).toBeInvalid();
    expect(room).toHaveAccessibleDescription(/Wrong room/);
    expect(screen.getByRole('button', { name: /tone/ })).toHaveAccessibleDescription(/Wrong tone/);
    expect(screen.getByRole('textbox', { name: 'message' })).not.toBeInvalid();
  });

  it('asks for a keyboard of numbers only when no minus sign is needed', () => {
    render(<Example />);

    const keyboard = (name: string) => screen.getByRole('textbox', { name }).inputMode;
    expect(keyboard('Volume (optional)')).toBe('text');
    expect(keyboard('year (optional)')).toBe('numeric');
  });

  it('inserts a reference where the cursor is, then lets the user go on writing', async () => {
    const user = userEvent.setup();
    render(<Example />);
    const message = screen.getByRole('textbox', { name: 'message' });

    await user.type(message, 'Rain in !');
    await user.keyboard('{ArrowLeft}');
    screen.getByRole('button', { name: 'Insert data: message' }).focus();
    await user.keyboard('{Enter}');
    const step = within(screen.getByRole('menu')).getByRole('group', { name: 'Trigger' });
    expect(within(step).getByRole('menuitem', { name: 'city' })).toHaveFocus();
    await user.keyboard('{Enter}');

    expect(values).toEqual({ message: 'Rain in {{ trigger.city }}!' });
    await waitFor(() => expect(message).toHaveFocus());
    await user.keyboard(' now');
    expect(values).toEqual({ message: 'Rain in {{ trigger.city }} now!' });
  });

  it('offers a reference only where the server takes one: in a text', () => {
    render(<Example />);

    const pickers = screen.getAllByRole('button', { name: /Insert data/ });
    expect(pickers.map((picker) => picker.getAttribute('aria-label'))).toEqual([
      'Insert data: Room',
      'Insert data: message',
    ]);
  });

  it('uses the labels of the server in the language of the interface', async () => {
    render(<Example />);

    await act(() => i18n.changeLanguage('fr'));

    expect(screen.getByRole('textbox', { name: 'Pièce' })).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Volume (facultatif)' })).toBeInTheDocument();
  });
});
