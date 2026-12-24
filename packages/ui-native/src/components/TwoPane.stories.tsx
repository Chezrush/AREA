import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Card } from './Card';
import { Text } from './Text';
import { TwoPane } from './TwoPane';

const meta = { title: 'Layout/TwoPane' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ height: 200 }}>
      <TwoPane
        isDetailShown={false}
        list={
          <Card>
            <Text>The list</Text>
          </Card>
        }
        detail={
          <Card variant="mandarine">
            <Text>The detail</Text>
          </Card>
        }
      />
    </View>
  ),
};
