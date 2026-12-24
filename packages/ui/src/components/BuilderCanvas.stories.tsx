import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleSlash, Split } from 'lucide-react';
import { AppBar } from './AppBar';
import { BuilderCanvas } from './BuilderCanvas';
import { BuilderStep, EmptyStep } from './BuilderStep';
import { Button } from './Button';
import { runStatus } from './run-status';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'AREA/BuilderCanvas' };

export default meta;

const ready = <StatusBadge {...runStatus.succeeded} label="Ready" />;
const step = (mark: string, title: string, subtitle: string) => (
  <BuilderStep
    mark={<ServiceDrop mark={mark} color="mandarine" size="lg" />}
    title={title}
    subtitle={subtitle}
    status={ready}
  />
);
const trigger = (
  <BuilderStep
    isTrigger
    mark={<ServiceDrop mark="Gh" color="cassis" size="lg" />}
    title="A release is published"
    subtitle="GitHub · area"
    status={ready}
  />
);
const common = {
  label: 'Steps of the AREA',
  words: { when: 'When', condition: 'If', reactions: 'Then' },
  endLabel: 'End',
  insertLabel: 'Add a step here',
  addLabel: 'Add a step',
  onInsert: () => {},
};

export const Branches: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => (
    <BuilderCanvas
      {...common}
      bar={
        <AppBar back={{ href: '#', label: 'Back' }} overline="Name of the AREA" title="Release">
          <Button size="sm" label="Save" />
        </AppBar>
      }
      trigger={trigger}
      condition={
        <BuilderStep
          isSelected
          mark={<ServiceDrop mark="" icon={Split} color="litchi" size="lg" />}
          title="It is not a pre-release"
          subtitle="Condition · Pre-release equals no"
          status={ready}
        />
      }
      steps={[
        { id: 'di', node: step('Di', 'Post a message', 'Discord · #news') },
        { id: 'gm', node: step('Gm', 'Send an email', 'Gmail · testers') },
      ]}
      otherwise={{
        yesLabel: 'If yes',
        label: 'Otherwise',
        steps: [],
        placeholder: (
          <EmptyStep icon={CircleSlash} label="Do nothing" description="The AREA stops there" />
        ),
      }}
    />
  ),
};

export const NoCondition: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => (
    <BuilderCanvas
      {...common}
      trigger={trigger}
      condition={<EmptyStep icon={Split} label="Add a condition" onPress={() => {}} />}
      steps={[{ id: 'di', node: step('Di', 'Post a message', 'Discord · #music') }]}
    />
  ),
};

export const Empty: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => (
    <BuilderCanvas
      {...common}
      hasTrigger={false}
      trigger={<EmptyStep label="Choose a trigger" onPress={() => {}} />}
      steps={[]}
      placeholder={<EmptyStep label="Add a reaction" onPress={() => {}} />}
    />
  ),
};
