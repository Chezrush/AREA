import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Check } from 'lucide-react-native';
import { Pressable, Text } from 'react-native';
import { List, ListRow } from './ListRow';
import { StatusBadge } from './StatusBadge';

describe('ListRow', () => {
  it('names a pressable row with its title, subtitle and value', async () => {
    const onPress = jest.fn();
    await render(
      <List title="Settings">
        <ListRow title="Language" subtitle="Of the application" value="English" onPress={onPress} />
      </List>,
    );
    expect(screen.getByRole('header', { name: 'Settings' })).toBeOnTheScreen();
    await fireEvent.press(
      screen.getByRole('button', { name: 'Language, Of the application, English' }),
    );
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('keeps the control at its end apart from the row', async () => {
    const onRow = jest.fn();
    const onControl = jest.fn();
    await render(
      <List>
        <ListRow
          title="Failures"
          onPress={onRow}
          trailing={
            <Pressable onPress={onControl}>
              <Text>Control</Text>
            </Pressable>
          }
        />
      </List>,
    );
    await fireEvent.press(screen.getByText('Control'));
    expect(onControl).toHaveBeenCalledTimes(1);
    expect(onRow).not.toHaveBeenCalled();
  });

  it('says the number to act on', async () => {
    await render(<ListRow title="Reviews" count={2} onPress={() => {}} />);
    expect(screen.getByRole('button', { name: 'Reviews, 2' })).toBeOnTheScreen();
  });

  it('writes calm states bare in a bare list', async () => {
    await render(
      <List isBare>
        <ListRow
          title="Triage"
          trailing={<StatusBadge kind="neutral" icon={Check} label="Active" />}
        />
      </List>,
    );
    expect(screen.getByText('Active').parent).toHaveStyle({ backgroundColor: 'transparent' });
  });
});
