import type { Meta, StoryObj } from '@storybook/react-vite';
import { ServiceDrop } from './ServiceDrop';
import { StepChain } from './StepChain';

const meta: Meta = { title: 'Structure/StepChain' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <StepChain
      label="Chain"
      steps={[
        {
          id: '1',
          mark: <ServiceDrop mark="Gh" color="cassis" />,
          title: 'A release is published',
          subtitle: 'GitHub',
          position: 'Step 1',
          note: 'Otherwise: nothing, the AREA stops there',
        },
        {
          id: '2',
          mark: <ServiceDrop mark="Di" color="curacao" />,
          title: 'Message in #announcements',
          subtitle: 'Discord',
          position: 'Step 2',
        },
      ]}
    />
  ),
};
