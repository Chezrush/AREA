import type { Meta, StoryObj } from '@storybook/react-vite';
import { CopyField } from './CopyField';

const meta: Meta = { title: 'Forms/CopyField' };

export default meta;

export const PublicLink: StoryObj = {
  render: () => (
    <div className="max-w-[420px]">
      <CopyField
        label="Public link"
        value="area.example/a/live-twitch-k3f9"
        copyLabel="Copy"
        copiedLabel="Copied"
      />
    </div>
  ),
};
