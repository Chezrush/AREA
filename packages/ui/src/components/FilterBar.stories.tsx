import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleAlert } from 'lucide-react';
import { FilterBar, FilterSelect, FilterToggle } from './FilterBar';

const roles = [
  { id: 'all', label: 'All' },
  { id: 'support', label: 'Support' },
];

const meta: Meta = { title: 'Forms/FilterBar' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <FilterBar label="Filters">
      <FilterSelect label="Role" options={roles} value="all" onChange={() => {}} />
      <FilterSelect label="State" options={roles} value="support" onChange={() => {}} isActive />
      <FilterToggle label="In error" icon={CircleAlert} isSelected={false} onChange={() => {}} />
    </FilterBar>
  ),
};
