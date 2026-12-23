import type { Meta, StoryObj } from '@storybook/react-vite';
import { Switch } from './Switch';

const meta: Meta = { title: 'Forms/Switch' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start">
      <Switch label="Enable Daily digest" showLabel />
      <Switch label="Enable New release" showLabel defaultSelected />
      <Switch label="Enable Paused AREA" showLabel isDisabled />
    </div>
  ),
};
