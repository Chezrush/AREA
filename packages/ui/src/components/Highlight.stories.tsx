import type { Meta, StoryObj } from '@storybook/react-vite';
import { Highlight } from './Highlight';
import { List, ListRow } from './ListRow';

const meta: Meta = { title: 'Structure/Highlight' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <List>
      <ListRow title={<Highlight text="Send a message" query="message" />} />
      <ListRow title={<Highlight text="Send a private message" query="message" />} />
    </List>
  ),
};
