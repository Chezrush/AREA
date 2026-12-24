import type { Meta, StoryObj } from '@storybook/react-vite';
import { FileDrop, FileSummary } from './FileDrop';

const meta: Meta = { title: 'Forms/FileDrop' };

export default meta;

export const States: StoryObj = {
  render: () => (
    <div className="flex max-w-[420px] flex-col gap-4">
      <FileDrop
        label="Drop an .area.json file"
        hint="or click to choose it"
        accept={['.json']}
        onSelect={() => {}}
      />
      <FileSummary name="release.area.json" detail="6 steps · 1 condition" />
      <FileSummary name="release.area.json" detail="4 KB" isInvalid invalidLabel="Refused" />
    </div>
  ),
};
