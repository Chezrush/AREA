import type { Meta, StoryObj } from '@storybook/react-vite';
import { ServiceStack } from './ServiceStack';

const meta: Meta = { title: 'Data/ServiceStack' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <ServiceStack
      label="Gmail and Microsoft To Do"
      services={[
        { id: 'gm', mark: 'Gm', color: 'grenadine' },
        { id: 'td', mark: 'Td', color: 'curacao' },
      ]}
    />
  ),
};
