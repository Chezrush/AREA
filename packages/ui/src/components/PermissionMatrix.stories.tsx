import type { Meta, StoryObj } from '@storybook/react-vite';
import { PermissionMatrix } from './PermissionMatrix';

const meta: Meta = { title: 'Back-office/PermissionMatrix' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <PermissionMatrix
      label="Roles and permissions"
      permissionLabel="Permission"
      yesLabel="Yes"
      noLabel="No"
      roles={[
        { id: 'support', label: 'Support' },
        { id: 'ops', label: 'Ops' },
      ]}
      groups={[
        {
          label: 'Clients',
          permissions: [{ id: 'view', label: 'See users', roles: ['support'] }],
        },
      ]}
    />
  ),
};
