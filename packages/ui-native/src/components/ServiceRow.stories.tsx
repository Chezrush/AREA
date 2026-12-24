import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { ServiceDrop } from './ServiceDrop';
import { ServiceRow } from './ServiceRow';

const meta = {
  title: 'Services/ServiceRow',
  component: ServiceRow,
} satisfies Meta<typeof ServiceRow>;

export default meta;

const noop = () => {};

export const Rows: StoryObj = {
  render: () => (
    <View style={{ width: 358, padding: 8 }}>
      <ServiceRow
        mark={<ServiceDrop mark="Gh" color="cassis" />}
        name="GitHub"
        detail="lea-martin · 2 AREAs"
        onPress={noop}
      />
      <ServiceRow
        mark={<ServiceDrop mark="Di" color="curacao" />}
        name="Discord"
        detail="Léa · Studio server · 4 AREAs"
        onPress={noop}
      />
      <ServiceRow mark={<ServiceDrop mark="Sp" />} name="Spotify" detail="Soon" isDisabled />
    </View>
  ),
};
