import type { Meta, StoryObj } from '@storybook/react-vite';
import { Avatar } from './Avatar';
import { Identity } from './Identity';

const meta: Meta = { title: 'Structure/Identity' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <Identity
        leading={<Avatar initials="LM" color="litchi" />}
        name="Léa Martin"
        detail="lea@example.com"
        href="/users/lea"
      />
      <Identity name="New builder" detail="new-builder" />
    </div>
  ),
};
