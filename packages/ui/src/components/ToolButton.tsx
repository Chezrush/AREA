import type { LucideIcon } from 'lucide-react';
import { Button as AriaButton, type ButtonProps as AriaButtonProps } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const tool = tv({
  base: [
    'inline-flex min-h-target min-w-target cursor-pointer items-center justify-center gap-2',
    'rounded-full bg-transparent text-ink type-label transition duration-press ease-standard',
    'hover:bg-s2 pressed:scale-95 disabled:cursor-not-allowed disabled:text-ink-2 disabled:opacity-55',
  ],
  variants: { withLabel: { true: 'px-3', false: '' } },
});

/** Props of {@link ToolButton}: a visible label, or a name for the icon alone. */
export type ToolButtonProps = {
  icon: LucideIcon;
  onPress?: AriaButtonProps['onPress'];
  isDisabled?: boolean;
} & ({ label: string; 'aria-label'?: never } | { label?: never; 'aria-label': string });

/** A quiet control for toolbars and rows, often an icon alone. */
export function ToolButton({ icon, onPress, isDisabled = false, ...name }: ToolButtonProps) {
  return (
    <AriaButton
      {...(onPress && { onPress })}
      {...(name['aria-label'] !== undefined && { 'aria-label': name['aria-label'] })}
      isDisabled={isDisabled}
      className={tool({ withLabel: name.label !== undefined })}
    >
      <Icon icon={icon} />
      {name.label}
    </AriaButton>
  );
}
