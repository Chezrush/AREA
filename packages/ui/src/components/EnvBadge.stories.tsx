import type { Meta, StoryObj } from '@storybook/react-vite';
import { EnvBadge } from './EnvBadge';

const meta: Meta = { title: 'Back-office/EnvBadge' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex gap-3">
      <EnvBadge env="production" label="Production" />
      <EnvBadge env="staging" label="Staging" />
    </div>
  ),
};
