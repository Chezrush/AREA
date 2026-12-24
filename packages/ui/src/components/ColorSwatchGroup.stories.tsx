import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { ColorSwatchGroup } from './ColorSwatchGroup';
import type { Tone } from './tones';

const meta: Meta = { title: 'Forms/ColorSwatchGroup' };

export default meta;

function Team() {
  const [value, setValue] = useState<Tone>('curacao');
  return (
    <ColorSwatchGroup
      label="Colour"
      value={value}
      onChange={setValue}
      swatches={[
        { id: 'mandarine', label: 'Mandarin' },
        { id: 'curacao', label: 'Curaçao' },
        { id: 'litchi', label: 'Lychee' },
        { id: 'pistache', label: 'Pistachio' },
        { id: 'grenadine', label: 'Grenadine' },
      ]}
    />
  );
}

export const Colors: StoryObj = { render: () => <Team /> };
