import type { Meta, StoryObj } from '@storybook/react-vite';
import { AreaDetail, type AreaDetailProps } from './area';
import { type Area, areas } from './areas-data';
import { AdminFrame, screenMeta } from './frame';
import { atWidth } from './screen-kit';

function AreaScreen(props: AreaDetailProps) {
  return (
    <AdminFrame current="areas" viewer={props.role ?? 'admin'}>
      <AreaDetail {...props} />
    </AdminFrame>
  );
}

const meta: Meta<typeof AreaScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Area',
  component: AreaScreen,
};

export default meta;

type Story = StoryObj<typeof AreaScreen>;

export const Default: Story = {};
export const PausedByTheTeam: Story = { args: { area: { ...(areas[0] as Area), state: 'team' } } };
export const NoRun: Story = { args: { view: 'empty' } };
export const Loading: Story = { args: { view: 'loading' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const ReadOnly: Story = { args: { role: 'readonly' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
