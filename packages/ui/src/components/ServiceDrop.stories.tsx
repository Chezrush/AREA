import type { Meta, StoryObj } from '@storybook/react-vite';
import { Zap } from 'lucide-react';
import { ServiceDrop } from './ServiceDrop';

const meta: Meta = { title: 'AREA/ServiceDrop' };

export default meta;

const colors = [
  'mandarine',
  'curacao',
  'litchi',
  'pistache',
  'grenadine',
  'cassis',
  'off',
] as const;

export const Colors: StoryObj = {
  render: () => (
    <div className="flex flex-wrap items-center gap-3">
      {colors.map((color) => (
        <ServiceDrop key={color} mark="Gm" color={color} />
      ))}
      <ServiceDrop mark="Ti" color="litchi" size="lg" icon={Zap} />
      <ServiceDrop mark="Di" color="curacao" size="sm" />
    </div>
  ),
};
