import type { Meta, StoryObj } from '@storybook/react-vite';
import { Notice } from './Notice';

const meta: Meta = { title: 'Structure/Notice' };

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <div className="flex max-w-lg flex-col gap-3">
      <Notice title="A new version is available" />
      <Notice kind="warning" title="Gmail expires soon" body="Connect it again." />
      <Notice kind="danger" title="Discord is disconnected" />
      <Notice kind="maintenance" title="Maintenance at 22:00" />
      <Notice title="You can close this" onDismiss={() => {}} dismissLabel="Close" />
    </div>
  ),
};
