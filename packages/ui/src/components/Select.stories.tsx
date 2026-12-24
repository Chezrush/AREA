import type { Meta, StoryObj } from '@storybook/react-vite';
import { Globe } from 'lucide-react';
import { Select } from './Select';

const meta: Meta = { title: 'Forms/Select' };

export default meta;

const options = [
  { id: 'gmail', label: 'Gmail' },
  { id: 'discord', label: 'Discord' },
  { id: 'spotify', label: 'Spotify', isDisabled: true },
];

export const States: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <Select label="Service" placeholder="Choose a service" options={options} />
      <Select
        label="Service"
        placeholder="Choose"
        options={options}
        defaultValue="gmail"
        icon={Globe}
      />
      <Select label="Service" placeholder="Choose" options={options} error="Choose a service" />
      <Select label="Service" placeholder="Choose" options={options} isDisabled />
    </div>
  ),
};
