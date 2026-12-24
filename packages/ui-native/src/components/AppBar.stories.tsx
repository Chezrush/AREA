import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { LoaderCircle } from 'lucide-react-native';
import { View } from 'react-native';
import { AppBar } from './AppBar';
import { StatusBadge } from './StatusBadge';
import { Switch } from './Switch';

const meta = { title: 'Navigation/AppBar' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <AppBar
        onBack={() => {}}
        backLabel="Back to my AREA"
        center={<StatusBadge kind="live" icon={LoaderCircle} label="Running" />}
        trailing={<Switch label="Enable Release" defaultSelected />}
      />
    </View>
  ),
};
