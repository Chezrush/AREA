import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { EmptyState } from './EmptyState';

const meta: Meta = { title: 'Structure/EmptyState' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <EmptyState
      title="No AREA yet"
      body="Connect two services, then link them."
      action={<Button label="Create an AREA" />}
    />
  ),
};
