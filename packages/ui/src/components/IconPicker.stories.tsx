import type { Meta, StoryObj } from '@storybook/react-vite';
import { Bug, ChartLine } from 'lucide-react';
import { IconPicker } from './IconPicker';

const meta: Meta = { title: 'Forms/IconPicker' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <IconPicker
      label="Icon"
      defaultValue="chart"
      choices={[
        { id: 'chart', label: 'Chart', icon: ChartLine },
        { id: 'bug', label: 'Bug', icon: Bug },
      ]}
      onChange={() => {}}
    />
  ),
};
