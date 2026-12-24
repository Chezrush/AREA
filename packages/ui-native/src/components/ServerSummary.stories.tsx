import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { ServerSummary } from './ServerSummary';

const meta = { title: 'Data/ServerSummary' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <ServerSummary
        title="AREA 1.4 answers, with 3 services."
        services={[
          { mark: 'Gh', name: 'GitHub', color: 'cassis' },
          { mark: 'Di', name: 'Discord', color: 'curacao' },
          { mark: 'Go', name: 'Google', color: 'mandarine' },
        ]}
      />
    </View>
  ),
};
