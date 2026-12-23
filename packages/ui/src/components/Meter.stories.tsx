import type { Meta, StoryObj } from '@storybook/react-vite';
import { Meter } from './Meter';

const meta: Meta = { title: 'Structure/Meter' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <Meter label="Storage" value={40} />
      <Meter label="Reviews" value={3} max={5} valueLabel="3 of 5" />
    </div>
  ),
};
