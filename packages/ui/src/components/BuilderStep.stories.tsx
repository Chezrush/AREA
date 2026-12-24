import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowDown, ArrowUp, CircleSlash, Split, Trash2 } from 'lucide-react';
import { BuilderStep, EmptyStep } from './BuilderStep';
import { runStatus } from './run-status';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';
import { StepConnector } from './StepConnector';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'AREA/BuilderStep' };

export default meta;

const mark = <ServiceDrop mark="Di" color="curacao" size="lg" />;
const ready = <StatusBadge {...runStatus.succeeded} label="Ready" />;

export const Chain: StoryObj = {
  render: () => (
    <div className="flex max-w-[436px] flex-col">
      <BuilderStep
        isTrigger
        mark={<ServiceDrop mark="Gh" color="cassis" size="lg" />}
        title="A release is published"
        subtitle="GitHub · area"
        status={ready}
      />
      <StepConnector isFromTrigger onInsert={() => {}} insertLabel="Add a step" />
      <EmptyStep
        icon={Split}
        label="Add a condition"
        description="Optional: the AREA goes on only if it is true"
        onPress={() => {}}
      />
      <StepConnector onInsert={() => {}} insertLabel="Add a step" />
      <BuilderStep mark={mark} title="Post a message" subtitle="Discord · #news" status={ready} />
      <StepConnector onInsert={() => {}} insertLabel="Add a step" />
      <BuilderStep
        mark={<ServiceDrop mark="Gm" color="grenadine" size="lg" />}
        title="Send an email"
        subtitle="Gmail · testers"
        error="A recipient is missing."
        isSelected
        tools={
          <>
            <ToolButton icon={ArrowUp} label="Move up" />
            <ToolButton icon={ArrowDown} label="Move down" />
            <ToolButton icon={Trash2} label="Delete" />
          </>
        }
      />
      <StepConnector endLabel="End" />
    </div>
  ),
};

export const States: StoryObj = {
  render: () => (
    <div className="flex max-w-[436px] flex-col gap-4">
      <BuilderStep mark={mark} title="Post a message" subtitle="Discord" />
      <BuilderStep mark={mark} title="Post a message" subtitle="Selected" isSelected />
      <BuilderStep mark={mark} title="Post a message" error="Connect Discord to use it" />
      <BuilderStep mark={mark} title="Post a message" subtitle="Running" isLive />
      <BuilderStep mark={mark} title="Post a message" subtitle="Just added" isNew />
      <EmptyStep label="Add a reaction" onPress={() => {}} />
      <EmptyStep icon={CircleSlash} label="Do nothing" description="The AREA stops there" />
    </div>
  ),
};
