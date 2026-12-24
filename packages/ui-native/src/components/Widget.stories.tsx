import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  Check,
  CircleAlert,
  CircleCheck,
  CirclePause,
  Layers,
  Lock,
  Moon,
  Plus,
  Unplug,
} from 'lucide-react-native';
import { View } from 'react-native';
import { LockWidget } from './LockWidget';
import { ServiceDrop } from './ServiceDrop';
import {
  MessageWidget,
  ReconnectWidget,
  RunsWidget,
  SummaryWidget,
  SwitchWidget,
  type WidgetRun,
  type WidgetSize,
} from './Widget';

const meta = {
  title: 'Outside the app/Widget',
} satisfies Meta;

export default meta;

const runs: WidgetRun[] = [
  {
    id: '1',
    time: '14:32',
    name: 'Release announcement',
    state: 'succeeded',
    stateLabel: 'Passed',
  },
  { id: '2', time: '14:20', name: 'Issue triage', state: 'retrying', stateLabel: 'Retrying' },
  { id: '3', time: '09:10', name: 'Release announcement', state: 'failed', stateLabel: 'Failed' },
];
const sizes: WidgetSize[] = ['small', 'medium', 'large'];
const row = { flexDirection: 'row', flexWrap: 'wrap', gap: 16, padding: 16 } as const;

export const Switches: StoryObj = {
  render: () => (
    <View style={row}>
      {[true, false].flatMap((isOn) =>
        sizes.map((size) => (
          <SwitchWidget
            key={`${size} ${isOn}`}
            size={size}
            name="Issue triage"
            tone="curacao"
            isOn={isOn}
            stateLabel={isOn ? 'Active' : 'Paused'}
            toggleLabel="Turn Issue triage on or off"
            detail="Starts on GitHub"
            lastRun="Last: 14:20"
            runs={runs}
          />
        )),
      )}
    </View>
  ),
};

export const Runs: StoryObj = {
  render: () => (
    <View style={row}>
      {sizes.map((size) => (
        <RunsWidget
          key={size}
          size={size}
          title="Latest runs"
          runs={runs}
          mark={<ServiceDrop mark="Gm" color="grenadine" size="sm" />}
        />
      ))}
    </View>
  ),
};

export const Summary: StoryObj = {
  render: () => (
    <View style={row}>
      {sizes.map((size) => (
        <SummaryWidget
          key={size}
          size={size}
          title="Today"
          failures={{ value: 1, label: 'Failed' }}
          successes={{ value: 9, label: 'Passed' }}
          active={{ value: 2, label: 'Active AREAs', icon: Layers }}
          headline="1 failure"
          caption="9 passed, 2 active"
          staleLabel="2 h ago"
          runs={runs}
          runsLabel="The failure, then the latest"
        />
      ))}
    </View>
  ),
};

export const Messages: StoryObj = {
  render: () => (
    <View style={row}>
      <MessageWidget
        size="small"
        icon={Plus}
        title="No AREA"
        description="Create one on the web, then choose it here."
      />
      <MessageWidget
        size="medium"
        icon={Lock}
        eyebrow="AREA"
        title="Sign in to AREA"
        description="to see your runs."
      />
      <MessageWidget
        size="medium"
        eyebrow="Services"
        title="All connected"
        description="Nothing to reconnect."
        isResolved
      />
      <MessageWidget
        size="large"
        eyebrow="Today"
        icon={Moon}
        title="Nothing ran"
        description="2 active AREAs, ready to go"
        isPoster
      />
    </View>
  ),
};

export const Reconnect: StoryObj = {
  render: () => (
    <View style={row}>
      {sizes.map((size) => (
        <ReconnectWidget
          key={size}
          size={size}
          stateLabel="To reconnect"
          service="Twitch"
          mark={<ServiceDrop mark="Tw" color="orgeat" size="sm" />}
          detail="Live Twitch is paused"
          actionLabel="Reconnect"
          points={[
            { icon: CirclePause, text: 'Live Twitch is paused since Monday' },
            { icon: CircleAlert, text: 'Monday’s live was not announced' },
            { icon: Check, text: 'Once reconnected, the next lives are announced' },
          ]}
        />
      ))}
    </View>
  ),
};

export const LockScreen: StoryObj = {
  render: () => (
    <View style={[row, { backgroundColor: '#173943', alignItems: 'center' }]}>
      <LockWidget
        shape="circular"
        icon={Unplug}
        label="Twitch access expired"
        value="Tw"
        caption="expired"
      />
      <LockWidget shape="circular" icon={CircleCheck} label="All connected" caption="connected" />
      <LockWidget
        shape="rectangular"
        icon={Unplug}
        label="Twitch to reconnect, Live Twitch paused"
        title="Reconnect Twitch"
        detail="Live Twitch is paused"
        staleLabel="2 h ago"
      />
      <LockWidget shape="inline" icon={Lock} label="AREA, sign in" title="AREA: sign in" />
    </View>
  ),
};
