import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { Popover } from './Popover';

const meta: Meta = { title: 'Overlays/Popover' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Popover label="Details" trigger={<Button label="Details" variant="line" />}>
      Last run 2 minutes ago.
    </Popover>
  ),
};
