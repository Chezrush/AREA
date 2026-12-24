import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { CodeInput } from './CodeInput';

function Example({ error }: { error?: string }) {
  const [value, setValue] = useState('4829');
  return (
    <CodeInput
      label="Code"
      digitLabel={(index) => `Digit ${index}`}
      value={value}
      onChange={setValue}
      {...(error !== undefined && { error })}
    />
  );
}

const meta: Meta = { title: 'Forms/CodeInput' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-5">
      <Example />
      <Example error="Wrong code. Try the next one." />
    </div>
  ),
};
