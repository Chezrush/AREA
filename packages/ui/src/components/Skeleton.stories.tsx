import type { Meta, StoryObj } from '@storybook/react-vite';
import { Skeleton } from './Skeleton';

const meta: Meta = { title: 'Base/Skeleton' };

export default meta;

export const Heights: StoryObj = {
  render: () => (
    <div aria-busy="true" className="flex flex-col gap-5">
      <Skeleton rows={3} />
      <Skeleton rows={2} height="row" />
      <Skeleton height="card" />
      <Skeleton rows={3} height="item" />
    </div>
  ),
};
