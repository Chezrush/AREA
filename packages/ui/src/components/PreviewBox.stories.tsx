import type { Meta, StoryObj } from '@storybook/react-vite';
import { ChartLine, Hand } from 'lucide-react';
import { PreviewBox, SidebarItemPreview } from './PreviewBox';

const meta: Meta = { title: 'Back-office/PreviewBox' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-md flex-col gap-4">
      <PreviewBox label="What the owner will see" icon={Hand}>
        Paused by the team: your AREA sends the same e-mail in a loop.
      </PreviewBox>
      <SidebarItemPreview
        label="In the sidebar"
        icon={ChartLine}
        itemLabel="Grafana"
        note="Opens in a new tab."
      />
    </div>
  ),
};
