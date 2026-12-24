import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck } from 'lucide-react';
import { CardGrid } from './CardGrid';
import { FlowChain } from './FlowChain';
import { StatusBadge } from './StatusBadge';
import { TemplateCard } from './TemplateCard';

const meta: Meta = { title: 'AREA/TemplateCard' };

export default meta;

const chain = (
  <FlowChain
    steps={[
      { id: 'gh', mark: 'Gh' },
      { id: 'di', mark: 'Di' },
      { id: 'gm', mark: 'Gm' },
    ]}
    summary="GitHub, then Discord, then Gmail"
  />
);

export const Store: StoryObj = {
  render: () => (
    <CardGrid size="sm">
      <TemplateCard
        tone="mandarine"
        href="#template"
        overline="AREA Store template"
        name="Every release announced everywhere"
        chain={chain}
        badges={<StatusBadge kind="ink" icon={CircleCheck} label="Verified" />}
      />
      <TemplateCard overline="AREA Store template" name="Never miss a live" chain={chain} />
    </CardGrid>
  ),
};
