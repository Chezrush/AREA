import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { RunList, RunRow } from './RunList';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

describe('RunList', () => {
  it('heads the runs of a day and opens one', async () => {
    const onPress = jest.fn();
    await render(
      <RunList title="Today">
        <RunRow
          time="14:20"
          title="Issue triage"
          subtitle="Issue #212"
          status={<StatusBadge {...runStatus.succeeded} label="Passed" />}
          onPress={onPress}
        />
      </RunList>,
    );
    expect(screen.getByRole('header', { name: 'Today' })).toBeOnTheScreen();
    expect(screen.getByText('Passed')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button'));
    expect(onPress).toHaveBeenCalled();
  });
});
