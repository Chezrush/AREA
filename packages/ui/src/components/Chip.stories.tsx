import type { Meta, StoryObj } from '@storybook/react-vite';
import { Hash } from 'lucide-react';
import { Chip } from './Chip';

const meta: Meta = { title: 'Base/Chip' };

export default meta;

export const Variants: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Chip label="Discord" />
      <Chip label="general" variant="soft" icon={Hash} />
      <Chip label="bare" variant="bare" />
    </div>
  ),
};

export const Toned: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Chip label="Beta" tone="curacao" icon={Hash} />
      <Chip label="Staff" tone="grenadine" removeLabel="Remove Staff" onRemove={() => {}} />
    </div>
  ),
};

export const Removable: StoryObj = {
  render: () => (
    <Chip label="me@example.com" variant="soft" removeLabel="Remove" onRemove={() => {}} />
  ),
};
