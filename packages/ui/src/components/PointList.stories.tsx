import type { Meta, StoryObj } from '@storybook/react-vite';
import { PointList } from './PointList';

const meta: Meta = { title: 'Structure/PointList' };

export default meta;

export const Invitation: StoryObj = {
  render: () => (
    <PointList
      title="Your role: member"
      points={[
        { id: 'edit', text: 'Create and edit the AREAs', marker: 'check', markerLabel: 'Allowed:' },
        {
          id: 'manage',
          text: 'No member management',
          marker: 'cross',
          markerLabel: 'Not allowed:',
        },
      ]}
    />
  ),
};
