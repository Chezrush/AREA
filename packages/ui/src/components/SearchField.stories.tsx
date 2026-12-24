import type { Meta, StoryObj } from '@storybook/react-vite';
import { SearchField } from './SearchField';

const meta: Meta = { title: 'Forms/SearchField' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <SearchField label="Search" clearLabel="Clear" placeholder="Search your AREA" />
      <SearchField label="Search" clearLabel="Clear" defaultValue="release" isLabelVisible />
    </div>
  ),
};
