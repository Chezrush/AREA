import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { RefreshCw, WifiOff } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { Notice } from './Notice';

const meta = { title: 'Feedback/Notice' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 10 }}>
      <Notice
        kind="warning"
        icon={WifiOff}
        title="No connection"
        body="You see what was shown at 14:32. The switches come back with the connection."
        action={<Button label="Try again" variant="soft" size="sm" icon={RefreshCw} />}
      />
      <Notice
        kind="danger"
        title="The message was not sent"
        body="Reconnect Twitch and the next lives will be announced."
        action={<Button label="Reconnect Twitch" variant="ink" size="sm" />}
      />
      <Notice title="A new version is here" onDismiss={() => {}} dismissLabel="Dismiss" />
      <Notice kind="maintenance" title="Maintenance tonight" body="From 2:00 to 2:30." />
    </View>
  ),
};
