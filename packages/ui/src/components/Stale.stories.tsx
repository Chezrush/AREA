import type { Meta, StoryObj } from '@storybook/react-vite';
import { Button } from './Button';
import { Notice } from './Notice';
import { Stale } from './Stale';

const meta: Meta = { title: 'Feedback/Stale' };

export default meta;

export const Offline: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <Notice
        kind="warning"
        title="Connection lost"
        body="You see what was shown at 14:32. We try again every 10 seconds."
        action={<Button size="sm" variant="soft" label="Retry" />}
      />
      <Stale isStale>
        <Button label="Save" />
      </Stale>
    </div>
  ),
};
