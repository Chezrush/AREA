import { palette } from '@area/ui-tokens';
import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Check, Layers, Unplug } from 'lucide-react-native';
import { LockWidget } from './LockWidget';
import {
  MessageWidget,
  ReconnectWidget,
  RunsWidget,
  SummaryWidget,
  SwitchWidget,
  WidgetAppearance,
  type WidgetRun,
} from './Widget';

const runs: WidgetRun[] = [1, 2, 3, 4].map((i) => ({
  id: `${i}`,
  time: `1${i}:00`,
  name: `Run ${i}`,
  state: 'succeeded',
  stateLabel: 'Passed',
}));

describe('widgets', () => {
  it('switches its AREA', async () => {
    const onToggle = jest.fn();
    await render(
      <SwitchWidget
        size="small"
        name="Triage"
        isOn
        stateLabel="Active"
        toggleLabel="Turn Triage off"
        onToggle={onToggle}
      />,
    );
    const toggle = screen.getByRole('switch', { name: 'Turn Triage off' });
    expect(toggle).toBeChecked();
    await fireEvent.press(toggle);
    expect(onToggle).toHaveBeenCalled();
    expect(screen.getByText('Active')).toBeOnTheScreen();
  });

  it('lists as many runs as its format holds', async () => {
    await render(<RunsWidget size="medium" title="Latest" runs={runs} />);
    expect(screen.getByText('Run 3')).toBeOnTheScreen();
    expect(screen.queryByText('Run 4')).toBeNull();
  });

  it('puts a failure first on the small summary', async () => {
    await render(
      <SummaryWidget
        size="small"
        title="Today"
        failures={{ value: 1, label: 'Failed' }}
        successes={{ value: 9, label: 'Passed' }}
        active={{ value: 2, label: 'Active', icon: Layers }}
        headline="1 failure"
        caption="9 passed"
        staleLabel="2 h ago"
      />,
    );
    expect(screen.getByText('1 failure')).toBeOnTheScreen();
    expect(screen.getByText('2 h ago')).toBeOnTheScreen();
  });

  it('says what a widget with nothing to show needs', async () => {
    await render(<MessageWidget size="small" title="Sign in" description="to see your runs." />);
    expect(screen.getByText('to see your runs.')).toBeOnTheScreen();
  });

  it('reconnects from the wider formats only', async () => {
    const onReconnect = jest.fn();
    const props = {
      stateLabel: 'To reconnect',
      service: 'Twitch',
      mark: null,
      detail: 'Paused',
      actionLabel: 'Reconnect',
      onReconnect,
    };
    await render(<ReconnectWidget size="small" {...props} />);
    expect(screen.queryByRole('button')).toBeNull();
    await render(<ReconnectWidget size="medium" {...props} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Reconnect' }));
    expect(onReconnect).toHaveBeenCalled();
  });

  it('lists the latest runs of its AREA on the large format only', async () => {
    const props = {
      name: 'Triage',
      isOn: true,
      stateLabel: 'Active',
      toggleLabel: 'Turn Triage off',
      runs,
    };
    await render(<SwitchWidget size="medium" {...props} />);
    expect(screen.queryByText('Run 1')).toBeNull();
    await render(<SwitchWidget size="large" {...props} />);
    expect(screen.getByText('Run 3')).toBeOnTheScreen();
    expect(screen.queryByText('Run 4')).toBeNull();
  });

  it('heads the runs of a large summary', async () => {
    await render(
      <SummaryWidget
        size="large"
        title="Today"
        failures={{ value: 0, label: 'Failed' }}
        successes={{ value: 9, label: 'Passed' }}
        active={{ value: 2, label: 'Active', icon: Layers }}
        headline="9 passed"
        caption="2 active"
        runs={runs}
        runsLabel="Latest"
      />,
    );
    expect(screen.getByText('Latest')).toBeOnTheScreen();
    expect(screen.getByText('Run 4')).toBeOnTheScreen();
  });

  it('says what a lost access stops on the large format', async () => {
    await render(
      <ReconnectWidget
        size="large"
        stateLabel="To reconnect"
        service="Twitch"
        mark={null}
        detail="Paused"
        actionLabel="Reconnect"
        points={[{ icon: Check, text: 'The next lives are announced' }]}
      />,
    );
    expect(screen.getByText('The next lives are announced')).toBeOnTheScreen();
  });

  it('reads a lock screen widget in one sentence', async () => {
    await render(
      <LockWidget
        shape="circular"
        icon={Unplug}
        label="Twitch access expired"
        value="Tw"
        caption="expired"
      />,
    );
    expect(screen.getByRole('image', { name: 'Twitch access expired' })).toBeOnTheScreen();
  });

  it('opens as one button and leaves its controls reachable', async () => {
    const onPress = jest.fn();
    const onToggle = jest.fn();
    await render(
      <SwitchWidget
        size="medium"
        name="Triage"
        isOn
        stateLabel="Active"
        toggleLabel="Turn Triage off"
        lastRun="Last: 14:20"
        onPress={onPress}
        onToggle={onToggle}
      />,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Triage, Active, Last: 14:20' }));
    await fireEvent.press(screen.getByRole('switch', { name: 'Turn Triage off' }));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(onToggle).toHaveBeenCalledTimes(1);
  });

  it('keeps a planned retry on a chip', async () => {
    await render(
      <RunsWidget
        size="medium"
        title="Last runs"
        runs={[{ id: 'r', time: '11:48', name: 'Triage', state: 'retrying', stateLabel: 'Retry' }]}
      />,
    );
    expect(screen.getByText('Retry').parent).toHaveStyle({ backgroundColor: palette.orgeat });
  });

  it('says that the state of a service is old', async () => {
    await render(
      <ReconnectWidget
        size="medium"
        stateLabel="To reconnect"
        service="Twitch"
        mark={null}
        detail="Paused"
        actionLabel="Reconnect"
        staleLabel="2 h ago"
      />,
    );
    expect(screen.getByText('2 h ago')).toBeOnTheScreen();
  });

  it('writes the eyebrow of a signed out widget under its disc', async () => {
    await render(
      <MessageWidget
        size="large"
        eyebrow="AREA"
        icon={Unplug}
        title="Sign in"
        description="To see your runs."
        isSignedOut
      />,
    );
    expect(screen.getByText('AREA')).toBeOnTheScreen();
  });
});

describe('widgets coloured by the system', () => {
  it('writes in the tint when the system tints the widgets', async () => {
    await render(
      <WidgetAppearance colours="tinted">
        <SummaryWidget
          size="small"
          title="Today"
          failures={{ value: 1, label: 'Failed' }}
          successes={{ value: 9, label: 'Passed' }}
          active={{ value: 2, label: 'Active', icon: Layers }}
          headline="1 failure"
          caption="9 passed"
        />
      </WidgetAppearance>,
    );
    expect(screen.getByText('1 failure')).toHaveStyle({ color: '#BFD4FF' });
  });
});
