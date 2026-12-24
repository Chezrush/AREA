import type { Meta, StoryObj } from '@storybook/react-vite';
import { Tabs } from './Tabs';

const meta: Meta = { title: 'Structure/Tabs' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Tabs
      label="Runs"
      items={[
        { id: 'mine', label: 'Mine', count: 3, content: 'My runs' },
        { id: 'team', label: 'Team', count: 14, content: 'Team runs' },
        { id: 'roles', label: 'Roles', content: 'Roles' },
      ]}
    />
  ),
};
