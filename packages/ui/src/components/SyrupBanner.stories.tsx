import type { Meta, StoryObj } from '@storybook/react-vite';
import { Check, Plug } from 'lucide-react';
import { Button } from './Button';
import { FlowChain } from './FlowChain';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';
import { SyrupBanner } from './SyrupBanner';

const meta: Meta = { title: 'Feedback/SyrupBanner' };

export default meta;

export const Reconnect: StoryObj = {
  render: () => (
    <SyrupBanner
      tone="grenadine"
      leading={<ServiceDrop mark="Tw" color="orgeat" size="lg" />}
      title="Twitch"
      level={3}
      text="lea_live · Twitch removed the access on 14 December. “Live Twitch” is paused."
      actions={<Button size="sm" variant="ink" label="Reconnect Twitch" />}
    />
  ),
};

export const Hero: StoryObj = {
  render: () => (
    <SyrupBanner
      tone="grenadine"
      size="hero"
      overline="Featured · Streaming"
      title="Never miss a live"
      text="Your Discord server is told as soon as you go live on Twitch."
      actions={
        <>
          <Button size="sm" variant="ink" label="See the template" />
          <StatusBadge kind="ink" icon={Check} label="AREA Store" />
        </>
      }
      aside={
        <FlowChain
          size="xl"
          steps={[
            { id: 'tw', mark: 'Tw', name: 'Twitch' },
            { id: 'di', mark: 'Di', name: 'Discord' },
          ]}
          summary="Twitch, then Discord"
          activeIndex={1}
        />
      }
    />
  ),
};

export const Strip: StoryObj = {
  render: () => (
    <SyrupBanner
      tone="pistache"
      size="strip"
      leading={<ServiceDrop mark="" icon={Plug} color="cassis" size="sm" />}
      text="You connect an account, you never install code."
    />
  ),
};
