import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { SegmentedControl } from './SegmentedControl';

const meta: Meta = { title: 'Structure/SegmentedControl' };

export default meta;

const options = [
  { id: 'all', label: 'All', count: 12 },
  { id: 'on', label: 'On', count: 9 },
  { id: 'failed', label: 'Failed', count: 1 },
];

function Demo({ isMultiple }: { isMultiple: boolean }) {
  const [selected, setSelected] = useState(['all']);
  return (
    <SegmentedControl
      label="Filter"
      options={options}
      selected={selected}
      onChange={setSelected}
      isMultiple={isMultiple}
    />
  );
}

export const Choice: StoryObj = { render: () => <Demo isMultiple={false} /> };

export const WithVisibleLabel: StoryObj = {
  render: () => (
    <SegmentedControl
      label="State"
      isLabelVisible
      options={options}
      selected={['all']}
      onChange={() => {}}
    />
  ),
};

export const Filters: StoryObj = { render: () => <Demo isMultiple /> };
