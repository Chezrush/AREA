import type { Meta, StoryObj } from '@storybook/react-vite';
import { KeyValue } from './KeyValue';

const meta: Meta = { title: 'Structure/KeyValue' };

export default meta;

const rows = [
  { label: 'Trigger', value: 'New email' },
  { label: 'Last run', value: '2 minutes ago' },
];

export const Layouts: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-5">
      <KeyValue rows={rows} />
      <KeyValue rows={rows} layout="stacked" />
    </div>
  ),
};
