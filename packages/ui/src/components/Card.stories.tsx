import type { Meta, StoryObj } from '@storybook/react-vite';
import { Card } from './Card';

const meta: Meta = { title: 'Structure/Card' };

export default meta;

export const Variants: StoryObj = {
  render: () => (
    <div className="grid max-w-lg gap-3 sm:grid-cols-2">
      {(
        [
          'surface',
          'soft',
          'mandarine',
          'curacao',
          'litchi',
          'pistache',
          'grenadine',
          'orgeat',
          'cassis',
        ] as const
      ).map((v) => (
        <Card key={v} variant={v}>
          {v}
        </Card>
      ))}
      <Card href="#card">A card that is a link</Card>
    </div>
  ),
};
