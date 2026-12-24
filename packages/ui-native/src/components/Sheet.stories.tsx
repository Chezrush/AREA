import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Bell } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { View } from 'react-native';
import { Button } from './Button';
import { NotificationPreview } from './NotificationPreview';
import { ServiceDrop } from './ServiceDrop';
import { Sheet } from './Sheet';
import { Text } from './Text';

const meta = { title: 'Feedback/Sheet' } satisfies Meta;

export default meta;

function Opened({
  children,
}: {
  children: (isOpen: boolean, setOpen: (isOpen: boolean) => void) => ReactNode;
}) {
  const [isOpen, setOpen] = useState(false);
  return (
    <View style={{ padding: 16 }}>
      <Button label="Open" variant="soft" onPress={() => setOpen(true)} />
      {children(isOpen, setOpen)}
    </View>
  );
}

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <Opened>
      {(isOpen, setOpen) => (
        <Sheet
          isOpen={isOpen}
          onOpenChange={setOpen}
          title="Shall we tell you?"
          closeLabel="Close"
          preview={
            <NotificationPreview
              icon={<ServiceDrop mark="/1" color="mandarine" size="sm" />}
              app="AREA"
              time="now"
              title="Live Twitch failed"
              body="Twitch asks for a new authorisation. Touch to reconnect."
            />
          }
        >
          <Text variant="strong">A notification only when an AREA fails or a review waits.</Text>
          <Button
            label="Turn notifications on"
            icon={Bell}
            isFullWidth
            onPress={() => setOpen(false)}
          />
          <Button label="Later" variant="soft" isFullWidth onPress={() => setOpen(false)} />
        </Sheet>
      )}
    </Opened>
  ),
};
