import type { Meta, StoryObj } from '@storybook/react-vite';
import { ServiceDrop } from './ServiceDrop';
import { ValuePill } from './ValuePill';

const meta: Meta = { title: 'AREA/ValuePill' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-4 rounded-card bg-s1 p-4">
      <p className="type-body">
        New mail: <ValuePill label="Subject" mark={<ServiceDrop mark="Gm" size="sm" />} /> from{' '}
        <ValuePill label="Sender" onPress={() => {}} />{' '}
        <ValuePill label="Label" error errorLabel="missing value" />
      </p>
      <ValuePill
        size="pick"
        label="Release name"
        mark={<ServiceDrop mark="Gh" size="sm" />}
        onPress={() => {}}
      />
    </div>
  ),
};
