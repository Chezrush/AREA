import type { Meta, StoryObj } from '@storybook/react-vite';
import { Avatar } from './Avatar';
import { List, ListRow } from './ListRow';
import { Switch } from './Switch';

const meta: Meta = { title: 'Structure/ListRow' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="max-w-lg">
      <List label="Members">
        <ListRow title="Ada" subtitle="Owner" leading={<Avatar initials="A" />} />
        <ListRow
          title="Daily digest"
          subtitle="Ran 2 minutes ago"
          href="#digest"
          trailing={<Switch label="Enable Daily digest" />}
        />
      </List>
    </div>
  ),
};
