import type { Meta, StoryObj } from '@storybook/react-vite';
import { Plus } from 'lucide-react';
import { useRef, useState } from 'react';
import { RichField, type RichFieldHandle, type RichPart } from './RichField';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'Forms/RichField' };

export default meta;

const references = {
  'trigger.name': { label: 'Release name' },
  'trigger.version': { label: 'Version' },
  'trigger.notes': { label: 'Release notes' },
};

function Demo() {
  const field = useRef<RichFieldHandle>(null);
  const [value, setValue] = useState<RichPart[]>([
    'Hello, version ',
    { ref: 'trigger.version' },
    ' is online. What changes: ',
    { ref: 'trigger.notes' },
  ]);
  return (
    <div className="flex max-w-[384px] flex-col gap-5">
      <RichField
        label="Message"
        isMultiline
        value={value}
        onChange={setValue}
        references={references}
        missingLabel="missing value"
        ref={field}
        labelAction={
          <ToolButton
            icon={Plus}
            label="Insert a value"
            onPress={() => field.current?.insert('trigger.name')}
          />
        }
      />
      <RichField
        label="Subject"
        value={['To test: ', { ref: 'trigger.gone' }]}
        onChange={() => {}}
        references={references}
        missingLabel="missing value"
        error="This value no longer exists. Choose another one."
      />
      <RichField
        label="Value to test"
        value={[]}
        onChange={() => {}}
        references={references}
        missingLabel="missing value"
        placeholder="Type or insert a value"
      />
    </div>
  );
}

export const Default: StoryObj = { render: () => <Demo /> };
