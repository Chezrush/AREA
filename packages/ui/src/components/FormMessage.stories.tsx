import type { Meta, StoryObj } from '@storybook/react-vite';
import { FormMessage } from './FormMessage';

const meta: Meta = { title: 'Forms/FormMessage' };

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-3">
      <FormMessage>Email or password is wrong</FormMessage>
      <FormMessage kind="success">Your profile is saved</FormMessage>
    </div>
  ),
};
