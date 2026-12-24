import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { useState } from 'react';
import { View } from 'react-native';
import { SpaceSwitcher } from './SpaceSwitcher';

const meta = { title: 'Navigation/SpaceSwitcher' } satisfies Meta;

export default meta;

function Demo() {
  const [selected, setSelected] = useState('me');
  return (
    <View style={{ padding: 16 }}>
      <SpaceSwitcher
        title="Switch space"
        closeLabel="Close"
        selected={selected}
        onChange={setSelected}
        note="Create a team or invite someone on the web."
        sections={[
          {
            title: 'Personal',
            spaces: [
              {
                id: 'me',
                name: 'My space',
                detail: '4 AREA',
                initials: 'LM',
                color: 'litchi',
                kind: 'person',
              },
            ],
          },
          {
            title: 'Teams',
            spaces: [
              {
                id: 'sl',
                name: 'Studio Léa',
                detail: 'Member · 14 AREA',
                initials: 'SL',
                color: 'curacao',
                kind: 'team',
              },
            ],
          },
        ]}
      />
    </View>
  );
}

export const Default: StoryObj<typeof meta> = {
  render: () => <Demo />,
};
