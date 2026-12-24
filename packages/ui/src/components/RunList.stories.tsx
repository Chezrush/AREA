import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck, LoaderCircle } from 'lucide-react';
import { FlowChain } from './FlowChain';
import { RunList, RunRow } from './RunList';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'AREA/RunList' };

export default meta;

const chain = (
  <FlowChain
    size="sm"
    steps={[
      { id: 'gh', mark: 'Gh' },
      { id: 'di', mark: 'Di' },
      { id: 'gm', mark: 'Gm' },
    ]}
    summary="GitHub, then Discord, then Gmail"
  />
);

export const Today: StoryObj = {
  render: () => (
    <RunList title="Today">
      <RunRow
        time="14:32"
        title="Publishing a release"
        subtitle="Release v2.4.0"
        chain={chain}
        status={<StatusBadge kind="live" icon={LoaderCircle} label="Running" />}
        detail="Step 2 of 3"
        href="#run"
      />
      <RunRow
        time="14:20"
        title="Issue triage"
        subtitle="Issue #212 “Crash at start”"
        chain={chain}
        status={<StatusBadge kind="ok" icon={CircleCheck} label="Succeeded" />}
        detail="2.1 s"
        href="#run"
      />
    </RunList>
  ),
};
