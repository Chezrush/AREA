import type { Meta, StoryObj } from '@storybook/react-vite';
import { RotateCw } from 'lucide-react';
import { Button } from './Button';
import { SelectionBar } from './SelectionBar';

const meta: Meta = { title: 'Data/SelectionBar' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <SelectionBar
      countLabel="3 selected"
      detail="All Gmail"
      clearLabel="Clear"
      onClear={() => {}}
      actions={<Button label="Retry the selection" icon={RotateCw} size="sm" />}
    />
  ),
};
