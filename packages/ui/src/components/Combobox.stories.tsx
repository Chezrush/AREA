import type { Meta, StoryObj } from '@storybook/react-vite';
import { Combobox } from './Combobox';

const meta: Meta = { title: 'Forms/Combobox' };

export default meta;

const options = [
  { id: 'gmail', label: 'Gmail' },
  { id: 'discord', label: 'Discord' },
  { id: 'spotify', label: 'Spotify', isDisabled: true },
];

export const Default: StoryObj = {
  render: () => (
    <div className="max-w-sm">
      <Combobox
        label="Service"
        openLabel="Show services"
        emptyLabel="No service matches"
        options={options}
      />
    </div>
  ),
};
