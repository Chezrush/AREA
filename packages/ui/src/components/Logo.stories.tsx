import type { Meta, StoryObj } from '@storybook/react-vite';
import { Logo } from './Logo';

const meta: Meta = { title: 'Base/Logo' };

export default meta;

export const Variants: StoryObj = {
  render: () => (
    <div className="flex items-center gap-6">
      <Logo size="sm" />
      <Logo />
      <Logo size="lg" />
      <Logo variant="mark" size="lg" />
    </div>
  ),
};
