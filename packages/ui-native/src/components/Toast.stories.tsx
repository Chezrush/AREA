import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Button } from './Button';
import { ToastRegion } from './Toast';
import { createToasts } from './toasts';

const meta = { title: 'Feedback/Toast' } satisfies Meta;

export default meta;

const toasts = createToasts();

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ height: 320, padding: 16, gap: 8 }}>
      <Button
        label="Show a toast"
        onPress={() => toasts.show({ message: 'AREA paused', kind: 'success' })}
      />
      <Button
        label="Show one with an action"
        variant="soft"
        onPress={() =>
          toasts.show({ message: 'AREA deleted', action: { label: 'Undo', onPress: () => {} } })
        }
      />
      <ToastRegion toasts={toasts} label="Messages" closeLabel="Close" bottomOffset={16} />
    </View>
  ),
};
