import type { Meta, StoryObj } from '@storybook/react-vite';
import { AuditScreen } from './audit';
import { screenMeta } from './frame';
import { atWidth } from './screen-kit';

const meta: Meta<typeof AuditScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Audit',
  component: AuditScreen,
};

export default meta;

type Story = StoryObj<typeof AuditScreen>;

export const Default: Story = {};
export const Loading: Story = { args: { view: 'loading' } };
export const Empty: Story = { args: { view: 'empty' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
