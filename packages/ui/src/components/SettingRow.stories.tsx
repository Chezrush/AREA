import type { Meta, StoryObj } from '@storybook/react-vite';
import { NumberStepper } from './NumberStepper';
import { SettingList, SettingRow } from './SettingRow';

const meta: Meta = { title: 'Forms/SettingRow' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <SettingList label="Settings">
      <SettingRow title="Attempts" description="Before a run fails for good." note="Default: 5">
        {({ labelledBy, describedBy }) => (
          <NumberStepper
            aria-labelledby={labelledBy}
            aria-describedby={describedBy}
            value={4}
            onChange={() => {}}
            minValue={1}
            maxValue={10}
            unit="attempts"
            decrementLabel="Fewer"
            incrementLabel="More"
          />
        )}
      </SettingRow>
    </SettingList>
  ),
};
