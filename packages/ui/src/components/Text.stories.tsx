import type { Meta, StoryObj } from '@storybook/react-vite';
import { Text } from './Text';

const meta: Meta = { title: 'Base/Text' };

export default meta;

export const Styles: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-2">
      {(['body', 'strong', 'label', 'caption'] as const).map((variant) => (
        <Text key={variant} variant={variant}>
          {variant}
        </Text>
      ))}
    </div>
  ),
};

export const Tones: StoryObj = {
  render: () => (
    <div className="flex gap-4">
      {(['default', 'muted', 'danger', 'success', 'warning'] as const).map((tone) => (
        <Text key={tone} tone={tone}>
          {tone}
        </Text>
      ))}
    </div>
  ),
};
