import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { CheckList } from './CheckList';

const meta = { title: 'Data/CheckList' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <CheckList
        allowedLabel="Allowed"
        deniedLabel="Not allowed"
        items={[
          { label: 'Turn the AREA of the team on and off' },
          { label: 'Create and edit on the web' },
          { label: 'Manage the members', isAllowed: false },
        ]}
      />
    </View>
  ),
};
