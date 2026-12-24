import type { Meta, StoryObj } from '@storybook/react-vite';
import { screenMeta } from './frame';
import { RunsScreen } from './runs';
import { atWidth } from './screen-kit';

const meta: Meta<typeof RunsScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Runs',
  component: RunsScreen,
};

export default meta;

type Story = StoryObj<typeof RunsScreen>;

export const Default: Story = {};
export const Loading: Story = { args: { view: 'loading' } };
export const Empty: Story = { args: { view: 'empty' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const FailedForGood: Story = { args: { tab: 'failed' } };
export const NoFailure: Story = { args: { tab: 'failed', view: 'empty' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
