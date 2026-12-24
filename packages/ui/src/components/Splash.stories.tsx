import type { Meta, StoryObj } from '@storybook/react-vite';
import { Splash } from './Splash';

const meta: Meta = { title: 'Layout/Splash' };

export default meta;

export const Loading: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => <Splash label="AREA, loading" />,
};

export const Launch: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => <Splash label="AREA, loading" onDone={() => {}} />,
};
