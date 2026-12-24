import type { Meta, StoryObj } from '@storybook/react-vite';
import { Link2 } from 'lucide-react';
import { SavedViews } from './SavedViews';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'Navigation/SavedViews' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <SavedViews
      label="Saved views"
      current="all"
      views={[
        { id: 'all', label: 'All', count: '18 240', href: '#all' },
        { id: 'watch', label: 'To watch', count: '14', href: '#watch', isSaved: true },
      ]}
      actions={<ToolButton icon={Link2} label="Copy the link" />}
    />
  ),
};
