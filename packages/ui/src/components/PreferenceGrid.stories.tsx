import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { PreferenceGrid } from './PreferenceGrid';

const meta: Meta = { title: 'Forms/PreferenceGrid' };

export default meta;

function Demo() {
  const [on, setOn] = useState(['failed:mail', 'failed:phone', 'review:mail', 'weekly:phone']);
  return (
    <PreferenceGrid
      label="Notifications"
      rowHeading="When"
      columns={[
        { id: 'mail', label: 'By e-mail' },
        { id: 'phone', label: 'On the phone' },
      ]}
      rows={[
        { id: 'failed', title: 'An AREA fails', description: 'At once, with what to do' },
        { id: 'review', title: 'A review waits for you', description: 'Before it expires' },
        { id: 'weekly', title: 'The summary of the week', description: 'On Monday morning' },
      ]}
      isOn={(row, column) => on.includes(`${row}:${column}`)}
      onChange={(row, column, next) => {
        const key = `${row}:${column}`;
        setOn(next ? [...on, key] : on.filter((other) => other !== key));
      }}
      switchLabel={(row, column) => `${row.title}, ${column.label}`}
    />
  );
}

export const Default: StoryObj = { render: () => <Demo /> };
