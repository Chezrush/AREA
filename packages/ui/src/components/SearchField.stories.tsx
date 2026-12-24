import type { Meta, StoryObj } from '@storybook/react-vite';
import { SearchField } from './SearchField';

const meta: Meta = { title: 'Forms/SearchField' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="max-w-sm">
      <SearchField label="Search" clearLabel="Clear" placeholder="Search your AREA" />
    </div>
  ),
};
