import type { Meta, StoryObj } from '@storybook/react-vite';
import { Heading } from './Heading';

const meta: Meta = { title: 'Base/Heading' };

export default meta;

export const Levels: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <Heading level={1}>Page title</Heading>
      <Heading level={2}>Section title</Heading>
      <Heading level={3}>Title</Heading>
      <Heading level={4}>Subtitle</Heading>
    </div>
  ),
};
