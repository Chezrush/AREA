import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { LogOut } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { View } from 'react-native';
import { Button } from './Button';
import { Dialog } from './Dialog';
import { DialogButton } from './DialogButton';
import { Text } from './Text';

const meta = { title: 'Feedback/Dialog' } satisfies Meta;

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
        <Dialog
          isOpen={isOpen}
          onOpenChange={setOpen}
          title="Sign out?"
          icon={LogOut}
          actions={
            <>
              <DialogButton label="Cancel" onPress={() => setOpen(false)} />
              <DialogButton label="Sign out" onPress={() => setOpen(false)} isStrong />
            </>
          }
        >
          <Text tone="muted">Your AREA keep running on the server.</Text>
        </Dialog>
      )}
    </Opened>
  ),
};
