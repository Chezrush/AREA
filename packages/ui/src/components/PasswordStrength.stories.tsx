import type { Meta, StoryObj } from '@storybook/react-vite';
import { PasswordStrength } from './PasswordStrength';

const meta: Meta = { title: 'Forms/PasswordStrength' };

export default meta;

export const Scores: StoryObj = {
  render: () => (
    <div className="flex max-w-[360px] flex-col gap-4">
      <PasswordStrength
        label="Password strength"
        score={1}
        message="Too short: 12 characters at least."
      />
      <PasswordStrength
        label="Password strength"
        score={3}
        message="Strong: 12 characters and a digit."
      />
    </div>
  ),
};
