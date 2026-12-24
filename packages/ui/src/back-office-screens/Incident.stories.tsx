import type { Meta, StoryObj } from '@storybook/react-vite';
import { AdminFrame, screenMeta } from './frame';
import { IncidentDetail } from './incident-detail';
import { RoleBanner } from './list-kit';
import { atWidth } from './screen-kit';

const meta = { title: 'Back-office/Screens/Incident', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

const admin = () => (
  <AdminFrame current="incidents">
    <IncidentDetail />
  </AdminFrame>
);

export const Default: Story = { render: admin };
const viewer = 'support';
export const Support: Story = {
  render: () => (
    <AdminFrame current="incidents" viewer={viewer}>
      <RoleBanner role={viewer} />
      <IncidentDetail lockedReason="Reserved for the Ops role" />
    </AdminFrame>
  ),
};
export const Phone390: Story = { ...atWidth('phone390'), render: admin };
