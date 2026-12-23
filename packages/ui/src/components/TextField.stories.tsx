import type { Meta, StoryObj } from '@storybook/react-vite';
import { Mail } from 'lucide-react';
import { TextField } from './TextField';

const meta: Meta = { title: 'Forms/TextField' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <TextField label="Email" placeholder="you@example.org" icon={Mail} />
      <TextField label="Email" defaultValue="ada" error="Add an @ and a domain" />
      <TextField label="Name" defaultValue="Ada" hint="Shown to your team" isDisabled />
      <TextField label="Message" isMultiline />
    </div>
  ),
};
