import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Bell, Languages } from 'lucide-react-native';
import { View } from 'react-native';
import { Icon } from './Icon';
import { List, ListRow } from './ListRow';
import { ServiceDrop } from './ServiceDrop';
import { Switch } from './Switch';

const meta = { title: 'Layout/ListRow' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 16 }}>
      <List title="Connected" label="Connected services">
        <ListRow
          leading={<ServiceDrop mark="Gh" color="cassis" />}
          title="GitHub"
          subtitle="lea-martin · 2 AREA"
          onPress={() => {}}
        />
        <ListRow
          leading={<ServiceDrop mark="Di" color="curacao" />}
          title="Discord"
          subtitle="Studio server · 4 AREA"
          onPress={() => {}}
        />
      </List>
      <List title="Settings">
        <ListRow
          leading={<Icon icon={Languages} />}
          title="Language"
          value="English"
          onPress={() => {}}
        />
        <ListRow
          leading={<Icon icon={Bell} />}
          title="An AREA fails"
          trailing={<Switch label="Notify when an AREA fails" defaultSelected />}
        />
      </List>
    </View>
  ),
};
