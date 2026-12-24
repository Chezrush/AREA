import type { Meta, StoryObj } from '@storybook/react-vite';
import { Construction, Eye, TriangleAlert } from 'lucide-react';
import { Banner } from './Banner';
import { Button } from './Button';

const meta: Meta = { title: 'Feedback/Banner' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-3">
      <Banner icon={Eye}>You can read this page, not change it.</Banner>
      <Banner icon={TriangleAlert} title="Twitch is unstable." tone="mandarine">
        Some AREAs may be late.
      </Banner>
      <Banner icon={TriangleAlert} tone="outline">
        Nothing is applied until a second administrator approves.
      </Banner>
      <Banner
        icon={Construction}
        title="Maintenance mode is on"
        tone="grenadine"
        actions={<Button label="Turn off" variant="ink" size="sm" />}
      >
        since 06:00.
      </Banner>
    </div>
  ),
};
