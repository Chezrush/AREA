import type { Meta, StoryObj } from '@storybook/react-vite';
import { ServiceDrop } from './ServiceDrop';
import { ValuePill } from './ValuePill';

const meta: Meta = { title: 'AREA/ValuePill' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <p className="type-body">
      New mail: <ValuePill label="Subject" mark={<ServiceDrop mark="Gm" size="sm" />} /> from{' '}
      <ValuePill label="Sender" onPress={() => {}} />{' '}
      <ValuePill label="Label" error errorLabel="missing value" />
    </p>
  ),
};
