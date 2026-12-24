import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Button } from './Button';
import { HeroPanel } from './HeroPanel';
import { ScreenTitle } from './ScreenTitle';
import { Text } from './Text';

const meta = { title: 'Layout/HeroPanel' } satisfies Meta;

export default meta;

const words1 = 'Server found';

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ height: 520 }}>
      <HeroPanel
        color="pistache"
        topInset={16}
        header={<ScreenTitle size="sm">{words1}</ScreenTitle>}
      >
        <Text>AREA runs on a server.</Text>
        <Button label="Continue" isFullWidth />
      </HeroPanel>
    </View>
  ),
};
