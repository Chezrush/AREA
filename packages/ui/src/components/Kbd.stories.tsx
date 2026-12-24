import type { Meta, StoryObj } from '@storybook/react-vite';
import { Kbd } from './Kbd';

const meta: Meta = { title: 'Foundations/Kbd' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <p className="flex items-center gap-2 text-ink">
      <Kbd>J</Kbd>
      <Kbd>Enter</Kbd>
    </p>
  ),
};
