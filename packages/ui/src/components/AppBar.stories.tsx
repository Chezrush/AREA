import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pencil } from 'lucide-react';
import { useState } from 'react';
import { AppBar } from './AppBar';
import { Button } from './Button';
import { StatusBadge } from './StatusBadge';
import { Switch } from './Switch';

const meta: Meta = { title: 'Navigation/AppBar' };

export default meta;

function Builder() {
  const [title, setTitle] = useState('Publishing a release');
  return (
    <AppBar
      back={{ href: '#areas', label: 'Back to my AREAs' }}
      overline="Name of the AREA"
      title={title}
      onTitleChange={setTitle}
    >
      <StatusBadge kind="warn" icon={Pencil} label="Not saved" />
      <Switch isLabelFirst label="Active" defaultSelected />
      <Button size="sm" label="Save" />
    </AppBar>
  );
}

export const Editable: StoryObj = { render: () => <Builder /> };
