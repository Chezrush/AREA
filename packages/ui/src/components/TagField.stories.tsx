import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { TagField, type TagFieldProps } from './TagField';

const meta: Meta = { title: 'Forms/TagField' };

export default meta;

function Demo(props: Partial<TagFieldProps>) {
  const [values, setValues] = useState(['marc@studio.example', 'julie@example.org']);
  return (
    <div className="max-w-[420px]">
      <TagField
        label="E-mail addresses"
        type="email"
        placeholder="Add an address"
        hint="Separate the addresses with a comma. 10 at most."
        removeLabel={(value) => `Remove ${value}`}
        {...props}
        values={values}
        onChange={setValues}
      />
    </div>
  );
}

export const Default: StoryObj = { render: () => <Demo /> };

export const InError: StoryObj = {
  render: () => (
    <Demo error="“julie@example” is not a complete address. Add the end, such as .org." />
  ),
};
