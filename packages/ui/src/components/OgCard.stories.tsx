import type { Meta, StoryObj } from '@storybook/react-vite';
import { ShieldCheck, Store, Users, Zap } from 'lucide-react';
import { OgCard } from './OgCard';

const meta: Meta = { title: 'Share/OgCard' };

export default meta;

const chain = [
  { id: 'tw', mark: 'Tw', color: 'litchi' },
  { id: 'di', mark: 'Di', color: 'curacao' },
] as const;
const owner = { initials: 'LM', name: 'Léa Martin', detail: '@lea-martin' };
const width = 560;

export const Area: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="mandarine"
      kindLabel="Shared AREA"
      title="Live Twitch"
      description="When a channel goes live, tell me on Discord"
      chain={chain}
      isChainAbove
      owner={owner}
      stats={[{ id: 'runs', value: '312', label: 'runs this month' }]}
    />
  ),
};

export const LongArea: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="orgeat"
      kindLabel="Shared AREA"
      title="Publishing a release, with pre-releases filtered"
      description="GitHub publishes a release: the team is told on Discord"
      chain={[...chain, { id: 'gm', mark: 'Gm', color: 'grenadine' }]}
      moreSteps="+2 steps"
      owner={owner}
      stats={[{ id: 'ok', value: '99 %', label: 'success over 30 days' }]}
    />
  ),
};

export const Template: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="pistache"
      kindLabel="Store template"
      title="My artist of the moment"
      pills={[
        { id: 'free', label: 'Free template', icon: Store },
        { id: 'ok', label: 'Verified by AREA', icon: ShieldCheck },
      ]}
      chain={chain}
      owner={{
        initials: 'SL',
        color: 'cassis',
        name: 'Studio Léa',
        detail: 'Creator · 6 templates',
      }}
      stats={[{ id: 'installs', value: '1 240', label: 'installs' }]}
    />
  ),
};

export const Team: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="curacao"
      kindLabel="Team"
      title="Studio Léa"
      pills={[{ id: 'members', label: '8 members', icon: Users }]}
      description="The AREAs of the team: lives, releases and support"
      members={[
        { id: 'lm', initials: 'LM', color: 'litchi' },
        { id: 'hb', initials: 'HB', color: 'pistache' },
        { id: 'ih', initials: 'IH', color: 'mandarine' },
      ]}
      moreMembers="+4"
      stats={[{ id: 'areas', value: '14', label: 'team AREAs' }]}
    />
  ),
};

export const Profile: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="night"
      kindLabel="Profile"
      title="Léa Martin"
      portrait={{ initials: 'LM', color: 'litchi' }}
      subline="@lea-martin · Lyon"
      description="I automate my lives and the releases of the studio."
      chain={chain}
      stats={[
        { id: 'public', value: '12', label: 'public AREAs' },
        { id: 'models', value: '3', label: 'templates' },
      ]}
    />
  ),
};

export const Private: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="cassis"
      kindLabel="area.example"
      title="A private AREA"
      isLocked
      description="Its owner has not shared it. Sign in to see whether it is open to you."
      footnote={{ label: 'AREA · your services, linked', icon: Zap }}
    />
  ),
};

export const Configuration: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="litchi"
      kindLabel="Shared configuration"
      title="The live kit"
      description="4 AREAs ready to import"
      owner={owner}
      list={[
        { id: 'a', name: 'Live Twitch', chain },
        { id: 'b', name: 'Issue triage', chain },
      ]}
    />
  ),
};

export const Site: StoryObj = {
  render: () => (
    <OgCard
      width={width}
      tone="mandarine"
      kindLabel="area.example"
      title="Your services, linked."
      description="When this happens, do that. No code."
      scatter={[
        { id: 'gh', mark: 'Gh', color: 'cassis' },
        { id: 'di', mark: 'Di', color: 'curacao' },
        { id: 'gm', mark: 'Gm', color: 'grenadine' },
        { id: 'sp', mark: 'Sp', color: 'pistache' },
        { id: 'tw', mark: 'Tw', color: 'litchi' },
      ]}
    />
  ),
};
