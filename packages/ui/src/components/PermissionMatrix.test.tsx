import { cleanup, render, screen } from '@testing-library/react';
import { Crown } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { PermissionMatrix } from './PermissionMatrix';

afterEach(cleanup);

describe('PermissionMatrix', () => {
  it('answers yes or no in words for each role', () => {
    render(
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
      />,
    );
    expect(screen.getByRole('rowheader', { name: 'See users' })).toBeDefined();
    const [yes, no] = screen.getAllByRole('cell');
    expect(yes?.textContent).toBe('Yes');
    expect(no?.querySelector('[aria-label="No"]')).not.toBeNull();
  });

  it('answers with a drawing that keeps its name in the application', () => {
    render(
      <PermissionMatrix
        variant="app"
        label="Roles"
        permissionLabel="Permission"
        yesLabel="Yes"
        noLabel="No"
        roles={[{ id: 'owner', label: 'Owner', icon: Crown }]}
        groups={[{ permissions: [{ id: 'view', label: 'See AREAs', roles: ['owner'] }] }]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Yes' })).toBeDefined();
    expect(screen.getAllByRole('row')).toHaveLength(2);
  });
});
