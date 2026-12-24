import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowRight } from 'lucide-react';
import { Button } from './Button';
import { HeroCallout } from './HeroCallout';

const meta: Meta = { title: 'Feedback/HeroCallout' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <HeroCallout
      value="27"
      title="final failures to handle"
      detail="No retry is planned. 19 come from Gmail, 8 from Twitch."
      action={<Button label="Handle the failures" icon={ArrowRight} variant="ink" size="sm" />}
    />
  ),
};
