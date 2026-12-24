import type { Meta, StoryObj } from '@storybook/react-vite';
import { ProviderButton } from './ProviderButton';

const meta: Meta = { title: 'Forms/ProviderButton' };

export default meta;

export const Providers: StoryObj = {
  render: () => (
    <div className="flex max-w-[380px] flex-col gap-3">
      <ProviderButton mark="Go" label="Continue with Google" onPress={() => {}} />
      <ProviderButton mark="Ms" label="Continue with Microsoft" href="#microsoft" />
    </div>
  ),
};
