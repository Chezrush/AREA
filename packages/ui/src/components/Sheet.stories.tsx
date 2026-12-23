import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { Button } from './Button';
import { Sheet } from './Sheet';

const meta: Meta = { title: 'Overlays/Sheet' };

export default meta;

function Demo() {
  const [isOpen, setOpen] = useState(false);
  return (
    <>
      <Button label="Show filters" onPress={() => setOpen(true)} />
      <Sheet isOpen={isOpen} onOpenChange={setOpen} title="Filters" closeLabel="Close">
        Filters go here.
      </Sheet>
    </>
  );
}

export const Default: StoryObj = { render: () => <Demo /> };
