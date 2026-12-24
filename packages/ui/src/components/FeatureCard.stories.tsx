import type { Meta, StoryObj } from '@storybook/react-vite';
import { Crown, Download, Hand } from 'lucide-react';
import { Button } from './Button';
import { CardGrid } from './CardGrid';
import { FeatureCard } from './FeatureCard';
import { Text } from './Text';

const meta: Meta = { title: 'Structure/FeatureCard' };

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <CardGrid size="sm">
      <FeatureCard icon={Crown} title="Owner">
        <Text variant="label" tone="muted">
          Everything, including deleting the team.
        </Text>
      </FeatureCard>
      <FeatureCard icon={Download} tone="pistache" size="lg" title="Export an AREA">
        <Text>Your accounts and passwords are never included.</Text>
        <Button size="sm" variant="ink" label="Export the file" />
      </FeatureCard>
      <FeatureCard icon={Hand} tone="litchi" layout="row" isOutlined title="Refused">
        <Text variant="label">You said no. Nothing is broken.</Text>
      </FeatureCard>
    </CardGrid>
  ),
};
