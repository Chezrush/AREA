import type { Meta, StoryObj } from '@storybook/react-vite';
import { Bell } from 'lucide-react';
import { Icon } from './Icon';
import { Spinner } from './Spinner';

const meta: Meta = { title: 'Base/Icon and Spinner' };

export default meta;

export const Sizes: StoryObj = {
  render: () => (
    <div className="flex items-center gap-4">
      <Icon icon={Bell} size="sm" />
      <Icon icon={Bell} />
      <Spinner label="Loading" size="sm" />
      <Spinner label="Loading" />
    </div>
  ),
};
