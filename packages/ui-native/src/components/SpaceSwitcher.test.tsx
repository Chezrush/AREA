import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { SpaceSwitcher } from './SpaceSwitcher';

const sections = [
  {
    title: 'Teams',
    spaces: [
      {
        id: 'a',
        name: 'Studio',
        detail: '14 AREA',
        initials: 'SL',
        color: 'curacao',
        kind: 'team',
      },
      {
        id: 'b',
        name: 'Cinema',
        detail: '3 AREA',
        initials: 'AC',
        color: 'pistache',
        kind: 'team',
      },
    ],
  },
] as const;

describe('SpaceSwitcher', () => {
  it('lists the spaces and reports the chosen one', async () => {
    const onChange = jest.fn();
    await render(
      <SpaceSwitcher
        title="Switch space"
        closeLabel="Close"
        sections={sections}
        selected="a"
        onChange={onChange}
      />,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Studio' }));
    expect(screen.getByRole('radio', { name: 'Studio, 14 AREA' })).toBeChecked();
    await fireEvent.press(screen.getByRole('radio', { name: 'Cinema, 3 AREA' }));
    expect(onChange).toHaveBeenCalledWith('b');
    expect(screen.queryByRole('radio')).toBeNull();
  });

  it('can start with its sheet open', async () => {
    await render(
      <SpaceSwitcher
        title="Change space"
        closeLabel="Close"
        sections={sections}
        selected="a"
        onChange={jest.fn()}
        defaultOpen
      />,
    );
    expect(screen.getByRole('radio', { name: 'Cinema, 3 AREA' })).toBeOnTheScreen();
  });
});
