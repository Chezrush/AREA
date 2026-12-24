import type { Meta, StoryObj } from '@storybook/react-vite';
import { Construction, Siren } from 'lucide-react';
import { Button } from './Button';
import { Panel } from './Panel';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'Structure/Panel' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Panel title="Targeting" actions={<Button label="Go to 100 %" variant="ink" size="sm" />}>
      <p>Who sees the feature.</p>
    </Panel>
  ),
};

export const Incident: StoryObj = {
  render: () => (
    <Panel
      title="Twitch refuses some calls"
      href="#incident"
      tone="danger"
      eyebrow={
        <>
          <StatusBadge kind="bad" icon={Siren} label="Ongoing" />
          since 08:40
        </>
      }
    >
      <p>Affected services: Twitch.</p>
    </Panel>
  ),
};

export const WithLeading: StoryObj = {
  render: () => (
    <Panel
      title="Maintenance mode"
      leading={<ServiceDrop mark="" icon={Construction} />}
      actions={<Button label="Turn on" variant="danger" size="sm" />}
    >
      <p>Off. Turned on, it blocks every new run.</p>
    </Panel>
  ),
};

export const Bare: StoryObj = {
  render: () => (
    <Panel title="Sub-processors" isBare actions={<Button label="Add" variant="soft" size="sm" />}>
      <p>A table goes here.</p>
    </Panel>
  ),
};

export const Poster: StoryObj = {
  render: () => (
    <Panel title="Password" size="poster">
      <p>Changed 3 months ago.</p>
      <div>
        <Button label="Change the password" variant="soft" size="sm" />
      </div>
    </Panel>
  ),
};
