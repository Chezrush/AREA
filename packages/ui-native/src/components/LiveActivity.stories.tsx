import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { ExternalLink, Hourglass } from 'lucide-react-native';
import { View } from 'react-native';
import { DynamicIsland, LiveActivity, LiveUpdate, StatusBarChip } from './LiveActivity';
import { Logo } from './Logo';

const meta = {
  title: 'Outside the app/LiveActivity',
  component: LiveActivity,
} satisfies Meta<typeof LiveActivity>;

export default meta;

const progress = { current: 3, total: 4, label: 'Step 3 of 4' };
const box = { gap: 16, padding: 16, width: 403 } as const;
const open = { label: 'Open on the web', icon: ExternalLink };

export const LockScreen: StoryObj = {
  render: () => (
    <View style={box}>
      <LiveActivity
        appName="AREA"
        appMark={<Logo variant="app" size="sm" />}
        state="Step 3 of 4"
        title="Release announcement"
        detail="Creating the Calendar event"
        badge={{ letters: 'Gc' }}
        progress={progress}
      />
      <LiveActivity
        appName="AREA"
        appMark={<Logo variant="app" size="sm" />}
        state="Review"
        title="An answer waits for you"
        detail="Release announcement · mail to the testers"
        deadline="Expires in 2 h 48"
        deadlineIcon={Hourglass}
        action={open}
      />
    </View>
  ),
};

export const Island: StoryObj = {
  render: () => (
    <View style={box}>
      <DynamicIsland form="compact" label="Step 3 of 4" badge={{ letters: 'Gc' }} short="3/4" />
      <DynamicIsland form="minimal" label="Waiting" badge={{ icon: Hourglass }} short="2 h 48" />
      <DynamicIsland
        form="expanded"
        label="Step 3 of 4"
        badge={{ letters: 'Gc' }}
        short="3/4"
        eyebrow="Release announcement"
        title="Creating the Calendar event"
        progress={progress}
      />
    </View>
  ),
};

export const AndroidUpdate: StoryObj = {
  render: () => (
    <View style={box}>
      <LiveUpdate
        appName="AREA · now"
        appMark={<Logo variant="app" size="sm" />}
        title="Release announcement"
        text="Step 3 of 4 · Creating the Calendar event"
        progress={progress}
        actions={[{ label: 'See the run' }, { label: 'Stop following' }]}
      />
    </View>
  ),
};

export const AndroidStatusBar: StoryObj = {
  render: () => (
    <View style={box}>
      <StatusBarChip
        mark={<Logo variant="mark" size="sm" />}
        short="3/4"
        label="AREA, step 3 of 4"
      />
    </View>
  ),
};
