import type { Meta, StoryObj } from '@storybook/react-vite';
import { RadioGroup } from './RadioGroup';

const meta: Meta = { title: 'Forms/RadioGroup' };

export default meta;

const options = [
  { id: 'all', label: 'Every run' },
  { id: 'failures', label: 'Failures only' },
  { id: 'none', label: 'Never', isDisabled: true },
];

export const Default: StoryObj = {
  render: () => <RadioGroup label="Notify me" options={options} defaultValue="failures" />,
};
