import type { Meta, StoryObj } from '@storybook/react-vite';
import { NumberedList } from './NumberedList';

const meta: Meta = { title: 'Structure/NumberedList' };

export default meta;

export const Start: StoryObj = {
  render: () => (
    <NumberedList
      items={[
        { id: 'a', title: 'A trigger', body: 'What starts the AREA.' },
        { id: 'b', title: 'A condition, if you want', body: 'At most one.' },
        { id: 'c', title: 'One or more reactions', body: 'What AREA does, in order.' },
      ]}
    />
  ),
};
