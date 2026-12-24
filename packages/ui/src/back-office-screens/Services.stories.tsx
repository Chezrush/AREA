import type { Meta, StoryObj } from '@storybook/react-vite';
import { screenMeta } from './frame';
import { atWidth } from './screen-kit';
import { ServicesScreen } from './services';

const meta: Meta<typeof ServicesScreen> = {
  ...screenMeta,
  title: 'Back-office/Screens/Services',
  component: ServicesScreen,
};

export default meta;

type Story = StoryObj<typeof ServicesScreen>;

export const Default: Story = {};
export const Loading: Story = { args: { view: 'loading' } };
export const Empty: Story = { args: { view: 'empty' } };
export const LoadFailed: Story = { args: { view: 'error' } };
export const Support: Story = { args: { role: 'support' } };
export const ReadOnly: Story = { args: { role: 'readonly' } };
export const Tablet1024: Story = atWidth('tablet1024');
export const Phone390: Story = atWidth('phone390');
