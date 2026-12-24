import type { Meta, StoryObj } from '@storybook/react-vite';
import { Trash2 } from 'lucide-react';
import { useState } from 'react';
import { Button } from './Button';
import { Dialog } from './Dialog';

const meta: Meta = { title: 'Overlays/Dialog' };

export default meta;

function Demo({ isDanger }: { isDanger: boolean }) {
  const [isOpen, setOpen] = useState(false);
  const close = () => setOpen(false);
  return (
    <>
      <Button label="Delete the AREA" variant="line" onPress={() => setOpen(true)} />
      <Dialog
        isOpen={isOpen}
        onOpenChange={setOpen}
        title="Delete this AREA?"
        isDanger={isDanger}
        icon={Trash2}
        actions={
          <>
            <Button label="Cancel" variant="line" onPress={close} />
            <Button label="Delete" variant="danger" onPress={close} />
          </>
        }
      >
        Its history is deleted too.
      </Dialog>
    </>
  );
}

export const Confirmation: StoryObj = { render: () => <Demo isDanger={false} /> };

export const Danger: StoryObj = { render: () => <Demo isDanger /> };
