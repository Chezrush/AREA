import type { Meta, StoryObj } from '@storybook/react-vite';
import { PosterTitle } from './PosterTitle';

const meta: Meta = { title: 'Base/PosterTitle' };

export default meta;

export const Sizes: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-5">
      <PosterTitle size="hero">My services</PosterTitle>
      <PosterTitle level={2} size="page">
        Reviews
      </PosterTitle>
      <PosterTitle level={2} size="giant">
        {'Too many\ntries'}
      </PosterTitle>
    </div>
  ),
};
