import type { Meta, StoryObj } from '@storybook/react-vite';
import { NumberStepper } from './NumberStepper';

const meta: Meta = { title: 'Forms/NumberStepper' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <>
      <p id="name" className="type-label">
        Retention
      </p>
      <NumberStepper
        aria-labelledby="name"
        value={4}
        onChange={() => {}}
        minValue={1}
        maxValue={4}
        unit="days"
        decrementLabel="Fewer"
        incrementLabel="More"
      />
    </>
  ),
};
