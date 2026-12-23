import type { Meta, StoryObj } from '@storybook/react-vite';
import { Checkbox } from './Checkbox';

const meta: Meta = { title: 'Forms/Checkbox' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex flex-col">
      <Checkbox label="Email me on failure" />
      <Checkbox label="Weekly digest" defaultSelected />
      <Checkbox label="All services" isIndeterminate />
      <Checkbox label="Security alerts" defaultSelected isDisabled />
    </div>
  ),
};
