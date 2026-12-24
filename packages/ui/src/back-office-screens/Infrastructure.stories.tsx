import type { Meta, StoryObj } from '@storybook/react-vite';
import { screenMeta } from './frame';
import { InfrastructureScreen } from './infrastructure';
import { atWidth } from './screen-kit';

const meta: Meta<typeof InfrastructureScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Infrastructure',
  component: InfrastructureScreen,
};

export default meta;

type Story = StoryObj<typeof InfrastructureScreen>;

export const Default: Story = {};
export const Compose: Story = { args: { isCompose: true } };
export const Loading: Story = { args: { view: 'loading' } };
export const NothingInStaging: Story = { args: { view: 'empty' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
