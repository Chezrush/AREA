import type { Meta, StoryObj } from '@storybook/react-vite';
import { ScreenshotThumb } from './ScreenshotThumb';

const meta: Meta = { title: 'Back-office/ScreenshotThumb' };

export default meta;

export const Default: StoryObj = {
  render: () => <ScreenshotThumb label="Screenshot sent with the feedback" />,
};
