import type { Meta, StoryObj } from '@storybook/react-vite';
import { Switch } from './Switch';

const meta: Meta = { title: 'Forms/Switch' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-2">
      <Switch label="Enable Daily digest" showLabel />
      <Switch label="Enable New release" showLabel defaultSelected />
      <Switch label="Enable Paused AREA" showLabel defaultSelected isDisabled />
    </div>
  ),
};

export const OnASyrup: StoryObj = {
  render: () => (
    <div className="flex gap-6 rounded-block bg-curacao p-6 [--tone-ink:var(--area-cassis)]">
      <Switch label="Enable Daily digest" defaultSelected />
      <Switch label="Enable New release" />
      <Switch label="Enable Paused AREA" defaultSelected isDisabled />
    </div>
  ),
};
