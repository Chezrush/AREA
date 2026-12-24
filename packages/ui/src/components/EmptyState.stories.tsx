import type { Meta, StoryObj } from '@storybook/react-vite';
import { Layers, Lock } from 'lucide-react';
import { Button } from './Button';
import { EmptyState } from './EmptyState';

const meta: Meta = { title: 'Structure/EmptyState' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <EmptyState
      title="No AREA yet"
      body="Connect two services, then link them."
      action={<Button label="Create an AREA" />}
    />
  ),
};

export const Compact: StoryObj = {
  render: () => (
    <EmptyState
      size="compact"
      icon={Layers}
      title="No AREA"
      body="AREA are created in the application, by their owner."
      action={<Button label="Clear the filters" size="sm" />}
    />
  ),
};

export const NotInYourRole: StoryObj = {
  render: () => (
    <EmptyState
      size="compact"
      icon={Lock}
      title="Not in your role"
      lead="The audit log is reserved to the Ops and Administrator roles."
      body="This section is not in your bar: you reached it by a direct link."
      action={<Button label="Back to the overview" size="sm" />}
    />
  ),
};
