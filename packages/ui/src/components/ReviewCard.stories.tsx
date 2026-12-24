import type { Meta, StoryObj } from '@storybook/react-vite';
import { Check, X } from 'lucide-react';
import { Button } from './Button';
import { KeyValue } from './KeyValue';
import { ReviewCard } from './ReviewCard';
import { ServiceDrop } from './ServiceDrop';
import { TextField } from './TextField';

const meta: Meta = { title: 'AREA/ReviewCard' };

export default meta;

const props = {
  title: 'Publishing a release',
  mark: <ServiceDrop mark="Gm" color="grenadine" size="lg" />,
  subtitle: 'Send an email, Gmail · triggered at 16:40',
  expiry: {
    label: 'Expires in',
    remaining: '2 h 48 min',
    percent: 58,
    hint: 'Without an answer the step is refused.',
  },
  contentLabel: 'What leaves if you approve',
  actions: (
    <>
      <Button size="sm" icon={Check} label="Approve" />
      <Button size="sm" variant="line" icon={X} label="Refuse" />
    </>
  ),
};

export const States: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <ReviewCard {...props}>
        <KeyValue
          rows={[
            { label: 'To', value: 'testers@example.com' },
            { label: 'Subject', value: 'To test: v2.3.8' },
          ]}
        />
      </ReviewCard>
      <ReviewCard {...props} isEditing>
        <TextField label="To" defaultValue="testers@example.com" />
      </ReviewCard>
    </div>
  ),
};
