import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { DisabledWithReason } from './DisabledWithReason';

const meta: Meta = { title: 'Forms/DisabledWithReason' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <DisabledWithReason reason="Connect Discord to turn this AREA on">
      {(id) => <Button label="Turn on" isDisabled aria-describedby={id} />}
    </DisabledWithReason>
  ),
};
