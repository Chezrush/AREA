import type { Meta, StoryObj } from '@storybook/react-vite';
import { Avatar, AvatarStack } from './Avatar';

const meta: Meta = { title: 'Base/Avatar' };

export default meta;

export const SizesAndShapes: StoryObj = {
  render: () => (
    <div className="flex items-center gap-4">
      <Avatar initials="VA" size="sm" />
      <Avatar initials="GA" color="curacao" />
      <Avatar initials="JE" color="pistache" size="lg" />
      <Avatar initials="AR" color="litchi" shape="team" size="lg" />
      <Avatar initials="SL" color="curacao" shape="team" size="xl" />
      <Avatar initials="LM" color="cassis" />
    </div>
  ),
};

export const Stack: StoryObj = {
  render: () => (
    <AvatarStack>
      <Avatar initials="VA" />
      <Avatar initials="GA" color="curacao" />
      <Avatar initials="RA" color="grenadine" />
    </AvatarStack>
  ),
};
