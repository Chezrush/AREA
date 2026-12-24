import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Card } from './Card';
import { Heading } from './Heading';
import { Text } from './Text';

const meta = { title: 'Layout/Card' } satisfies Meta;

export default meta;

const release = 'Release';

const words1 = 'Surface';

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 10 }}>
      <Card>
        <Heading level={3}>{words1}</Heading>
        <Text tone="muted">A group of related content.</Text>
      </Card>
      <Card variant="soft">
        <Text>Soft</Text>
      </Card>
      <Card variant="curacao" onPress={() => {}} accessibilityLabel="Open the release">
        <Heading level={3} size="card">
          {release}
        </Heading>
        <Text>The whole card is pressed.</Text>
      </Card>
    </View>
  ),
};
