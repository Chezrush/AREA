import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Moon, Sun, SunMoon } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { Menu } from './Menu';

const meta = { title: 'Navigation/Menu' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ height: 260, padding: 16, alignItems: 'flex-end' }}>
      <Menu
        trigger={<Button label="Theme" variant="soft" />}
        onAction={() => {}}
        items={[
          { id: 'system', label: 'As the system', icon: SunMoon, isSelected: true },
          { id: 'light', label: 'Light', icon: Sun, isSelected: false },
          { id: 'dark', label: 'Dark', icon: Moon, isSelected: false },
        ]}
      />
    </View>
  ),
};
