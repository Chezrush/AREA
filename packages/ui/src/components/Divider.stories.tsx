import type { Meta, StoryObj } from '@storybook/react-vite';
import { Divider } from './Divider';

const meta: Meta = { title: 'Base/Divider' };

export default meta;

export const Orientations: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <Divider />
      <div className="flex h-6 gap-4">
        Left
        <Divider orientation="vertical" />
        Right
      </div>
    </div>
  ),
};
