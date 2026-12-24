import type { Meta, StoryObj } from '@storybook/react-vite';
import { Disclosure } from './Disclosure';

const meta: Meta = { title: 'Foundations/Disclosure' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-xl flex-col gap-3">
      <Disclosure title="Technical details">429 quota exceeded for gmail.send</Disclosure>
      <Disclosure title="Technical details" defaultExpanded>
        429 quota exceeded for gmail.send
      </Disclosure>
    </div>
  ),
};
