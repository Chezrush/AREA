import type { Meta, StoryObj } from '@storybook/react-vite';
import { InspectorPanel } from './InspectorPanel';
import { Select } from './Select';
import { ServiceDrop } from './ServiceDrop';

const meta: Meta = { title: 'AREA/InspectorPanel' };

export default meta;

export const Step: StoryObj = {
  render: () => (
    <InspectorPanel
      title="Send an email"
      subtitle="Gmail"
      mark={<ServiceDrop mark="Gm" color="grenadine" size="sm" />}
      onClose={() => {}}
      closeLabel="Close"
    >
      <Select
        label="Reaction"
        placeholder="Choose"
        options={[{ id: 'send', label: 'Send an email' }]}
      />
    </InspectorPanel>
  ),
};
