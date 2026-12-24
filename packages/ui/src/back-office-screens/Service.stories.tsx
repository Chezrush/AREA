import type { Meta, StoryObj } from '@storybook/react-vite';
import { AdminFrame, screenMeta } from './frame';
import { atWidth } from './screen-kit';
import { ServiceDetail, type ServiceDetailProps } from './service';

function ServiceScreen(props: ServiceDetailProps) {
  return (
    <AdminFrame current="services" viewer={props.role ?? 'admin'}>
      <ServiceDetail {...props} />
    </AdminFrame>
  );
}

const meta: Meta<typeof ServiceScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Service',
  component: ServiceScreen,
};

export default meta;

type Story = StoryObj<typeof ServiceScreen>;

export const Default: Story = {};
export const Disable: Story = { args: { isAskingAtStart: true } };
export const ReadOnly: Story = { args: { role: 'readonly' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
