import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { ServiceDrop } from './ServiceDrop';
import { ServiceRow } from './ServiceRow';

const meta: Meta = { title: 'AREA/ServiceRow' };

export default meta;

const mark = <ServiceDrop mark="Di" color="curacao" />;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-2">
      <ServiceRow mark={mark} name="Discord" detail="3 reactions" onPress={() => {}} />
      <ServiceRow mark={mark} name="Discord" trailing={<Button label="Connect" size="sm" />} />
      <ServiceRow mark={mark} name="Discord" detail="Unavailable" onPress={() => {}} isDisabled />
    </div>
  ),
};
