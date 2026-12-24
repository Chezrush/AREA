import type { Meta, StoryObj } from '@storybook/react-vite';
import { screenMeta } from './frame';
import { atWidth } from './screen-kit';
import { StoreScreen } from './store';

const meta: Meta<typeof StoreScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Store',
  component: StoreScreen,
};

export default meta;

type Story = StoryObj<typeof StoreScreen>;

export const Default: Story = {};
export const ExternalStores: Story = { args: { tab: 'stores' } };
export const Loading: Story = { args: { view: 'loading' } };
export const Empty: Story = { args: { view: 'empty' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
