import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { LogOut } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { View } from 'react-native';
import { ActionSheet } from './ActionSheet';
import { Button } from './Button';

const meta = { title: 'Feedback/ActionSheet' } satisfies Meta;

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
        <ActionSheet
          isOpen={isOpen}
          onOpenChange={setOpen}
          title="Sign out?"
          message="You will be signed out of this phone. Your AREA keep running on the server."
          icon={LogOut}
          actions={[{ id: 'out', label: 'Sign out', isDanger: true, onPress: () => {} }]}
          cancelLabel="Cancel"
        />
      )}
    </Opened>
  ),
};
