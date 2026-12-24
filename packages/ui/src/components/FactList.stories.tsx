import type { Meta, StoryObj } from '@storybook/react-vite';
import { Ban, Trash2 } from 'lucide-react';
import { FactList } from './FactList';

const meta: Meta = { title: 'Structure/FactList' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <FactList
      facts={[
        { icon: Trash2, text: 'The account and its 4 AREAs are deleted.' },
        { icon: Ban, text: 'It cannot be undone.' },
      ]}
    />
  ),
};
