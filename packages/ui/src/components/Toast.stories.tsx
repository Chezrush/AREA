import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { createToasts, ToastRegion } from './Toast';

const meta: Meta = { title: 'Overlays/Toast' };

export default meta;

const toasts = createToasts();

export const Default: StoryObj = {
  render: () => (
    <>
      <Button
        label="Delete"
        onPress={() =>
          toasts.show({
            message: 'AREA deleted',
            kind: 'success',
            action: { label: 'Undo', onPress: () => {} },
          })
        }
      />
      <ToastRegion toasts={toasts} label="Notifications" closeLabel="Close" />
    </>
  ),
};
