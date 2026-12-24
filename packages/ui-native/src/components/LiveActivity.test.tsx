import { palette } from '@area/ui-tokens';
import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { DynamicIsland, LiveActivity, LiveUpdate } from './LiveActivity';

const progress = { current: 3, total: 4, label: 'Step 3 of 4' };

describe('activity looks', () => {
  it('announces the progress on the lock screen', async () => {
    await render(
      <LiveActivity appName="AREA" state="Step 3 of 4" title="Release" progress={progress} />,
    );
    expect(screen.getByRole('progressbar', { name: 'Step 3 of 4' })).toHaveAccessibilityValue({
      now: 3,
      max: 4,
    });
  });

  it('offers its action', async () => {
    const onPress = jest.fn();
    await render(
      <LiveActivity
        appName="AREA"
        state="Review"
        title="Waiting"
        action={{ label: 'Open on the web', onPress }}
      />,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Open on the web' }));
    expect(onPress).toHaveBeenCalled();
  });

  it('names the small islands', async () => {
    await render(
      <DynamicIsland form="minimal" label="Step 3" badge={{ letters: 'Gc' }} short="3/4" />,
    );
    expect(screen.getByLabelText('Step 3')).toBeTruthy();
  });

  it('draws the Android update with its actions', async () => {
    await render(
      <LiveUpdate
        appName="AREA"
        title="Release"
        text="Step 3 of 4"
        progress={progress}
        actions={[{ label: 'See the run' }]}
      />,
    );
    expect(screen.getByRole('button', { name: 'See the run' })).toBeOnTheScreen();
    expect(screen.getByRole('progressbar')).toBeTruthy();
  });

  it('takes the colour of its outcome once over', async () => {
    await render(
      <LiveActivity
        appName="AREA"
        state="Failed"
        title="Failed at step 3"
        progress={{ current: 3, total: 4, label: 'Step 3 of 4' }}
        outcome="failed"
      />,
    );
    expect(screen.root).toHaveStyle({ backgroundColor: palette.grenadine });
    expect(screen.queryByText('3')).toBeNull();
    expect(screen.getByText('4')).toBeOnTheScreen();
  });
});
