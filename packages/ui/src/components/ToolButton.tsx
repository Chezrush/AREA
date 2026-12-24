import type { LucideIcon } from 'lucide-react';
import {
  Button as AriaButton,
  type ButtonProps as AriaButtonProps,
  Link as AriaLink,
} from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';
import { press } from './press';

const tool = tv({
  base: [
    'inline-flex min-h-target min-w-target cursor-pointer items-center justify-center gap-[7px]',
    'rounded-[12px] bg-transparent text-ink type-label',
    press,
    'hover:bg-s2 disabled:cursor-not-allowed disabled:text-ink-2 disabled:opacity-55',
  ],
  variants: { withLabel: { true: 'px-3', false: '' } },
});

/** Props of {@link ToolButton}: a visible label, or a name for the icon alone. */
export type ToolButtonProps = {
  icon: LucideIcon;
} & (
  | { onPress?: AriaButtonProps['onPress']; isDisabled?: boolean; href?: never; isNewTab?: never }
  /** A way somewhere else, such as to open one record from its row. */
  | {
      href: string;
      /** Its name must then say so. */
      isNewTab?: boolean;
      onPress?: never;
      isDisabled?: never;
    }
) &
  ({ label: string; 'aria-label'?: never } | { label?: never; 'aria-label': string });

/** A quiet control for toolbars and rows, often an icon alone. */
export function ToolButton({
  icon,
  onPress,
  isDisabled = false,
  href,
  isNewTab = false,
  ...name
}: ToolButtonProps) {
  const content = (
    <>
      <Icon icon={icon} size={name.label === undefined ? 'md' : 'sm'} />
      {name.label}
    </>
  );
  if (href !== undefined) {
    return (
      <AriaLink
        href={href}
        {...(isNewTab && { target: '_blank', rel: 'noreferrer' })}
        {...(name['aria-label'] !== undefined && { 'aria-label': name['aria-label'] })}
        className={`${tool({ withLabel: name.label !== undefined })} no-underline`}
      >
        {content}
      </AriaLink>
    );
  }
  return (
    <AriaButton
      {...(onPress && { onPress })}
      {...(name['aria-label'] !== undefined && { 'aria-label': name['aria-label'] })}
      isDisabled={isDisabled}
      className={tool({ withLabel: name.label !== undefined })}
    >
      {content}
    </AriaButton>
  );
}
