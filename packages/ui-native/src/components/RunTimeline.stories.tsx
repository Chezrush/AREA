import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { RunTimeline } from './RunTimeline';
import { ServiceDrop } from './ServiceDrop';

const meta = {
  title: 'Automation/RunTimeline',
  component: RunTimeline,
} satisfies Meta<typeof RunTimeline>;

export default meta;

export const Failed: StoryObj = {
  render: () => (
    <View style={{ width: 390, padding: 16 }}>
      <RunTimeline
        label="Steps of the run"
        steps={[
          {
            id: '1',
            title: 'A stream starts',
            subtitle: 'Twitch · lea_live',
            mark: <ServiceDrop mark="Tw" color="litchi" />,
            state: 'succeeded',
            stateLabel: 'Passed',
            time: '0.2 s',
            attempts: '1 attempt',
            panelsLabel: 'Received and produced',
            panels: [
              { title: 'Received', rows: [{ label: 'Channel', value: 'lea_live' }] },
              { title: 'Produced', rows: [{ label: 'Title', value: 'Friday night build' }] },
            ],
          },
          {
            id: '2',
            title: 'Read the title and the category',
            subtitle: 'Twitch · lea_live',
            mark: <ServiceDrop mark="Tw" color="litchi" />,
            state: 'failed',
            stateLabel: 'Failed',
            time: '1 min 30 in total',
            attempts: '3 attempts',
          },
        ]}
      />
    </View>
  ),
};
