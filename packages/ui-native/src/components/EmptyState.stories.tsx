import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { ExternalLink, Store } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { EmptyState } from './EmptyState';

const meta = { title: 'Feedback/EmptyState' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <EmptyState
        title="An AREA is created on the web, in the builder."
        body="It will show up here. You can turn it on, pause it and follow each run."
        action={
          <>
            <Button label="Open AREA on the web" icon={ExternalLink} isFullWidth />
            <Button label="See the templates" variant="soft" icon={Store} isFullWidth />
          </>
        }
      />
    </View>
  ),
};
