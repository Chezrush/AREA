import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { TeamHeader } from './TeamHeader';

const meta = { title: 'Identity/TeamHeader' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <TeamHeader
        initials="SL"
        color="curacao"
        countLabel="8 members"
        members={[
          { initials: 'LM', color: 'litchi' },
          { initials: 'HB', color: 'pistache' },
          { initials: 'IH', color: 'mandarine' },
        ]}
      />
    </View>
  ),
};
