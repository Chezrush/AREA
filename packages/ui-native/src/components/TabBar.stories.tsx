import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { History, Layers, Store, User } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { TabBar } from './TabBar';

const meta = { title: 'Navigation/TabBar' } satisfies Meta;

export default meta;

function Demo() {
  const [selected, setSelected] = useState('areas');
  return (
    <View style={{ paddingTop: 16 }}>
      <TabBar
        label="Main navigation"
        selected={selected}
        onChange={setSelected}
        items={[
          { id: 'areas', label: 'My AREA', icon: Layers },
          { id: 'history', label: 'History', icon: History, count: 2 },
          { id: 'store', label: 'Store', icon: Store },
          { id: 'profile', label: 'Profile', icon: User },
        ]}
      />
    </View>
  );
}

export const Default: StoryObj<typeof meta> = {
  render: () => <Demo />,
};
