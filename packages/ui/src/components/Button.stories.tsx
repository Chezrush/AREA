import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowRight, Plus } from 'lucide-react';
import { Button } from './Button';

const meta: Meta = { title: 'Base/Button' };

export default meta;

const variants = ['primary', 'ink', 'line', 'soft', 'danger'] as const;
const label = 'Create an AREA';

/** Every variant in both sizes. Hover, press and focus are tried with the pointer and keyboard. */
export const Variants: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-4">
      {(['md', 'sm'] as const).map((size) => (
        <div key={size} className="flex flex-wrap gap-3">
          {variants.map((variant) => (
            <Button key={variant} label={label} variant={variant} size={size} />
          ))}
        </div>
      ))}
    </div>
  ),
};

export const WithIcons: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Button label={label} icon={Plus} />
      <Button label="Continue" icon={ArrowRight} iconPosition="end" />
    </div>
  ),
};

export const DisabledAndPending: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Button label={label} isDisabled />
      <Button label={label} isPending pendingLabel="Creating" />
    </div>
  ),
};

export const FullWidth: StoryObj = {
  render: () => (
    <div className="flex max-w-[400px] flex-col gap-3">
      <Button label="Continue with Google" variant="soft" size="sm" isFullWidth />
      <Button label={label} isFullWidth />
    </div>
  ),
};

export const AsLink: StoryObj = { render: () => <Button label={label} href="#new" /> };
