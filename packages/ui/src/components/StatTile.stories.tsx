import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck } from 'lucide-react';
import { StatTile } from './StatTile';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'Data/StatTile' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <StatTile
      badge={<StatusBadge kind="ok" icon={CircleCheck} label="Succeeded" />}
      value="18 204"
      linkLabel="See in Runs"
      href="#runs"
    />
  ),
};

export const WithoutLink: StoryObj = {
  render: () => (
    <StatTile
      badge={<StatusBadge kind="ok" icon={CircleCheck} label="Delivered" />}
      value="2 104"
    />
  ),
};
