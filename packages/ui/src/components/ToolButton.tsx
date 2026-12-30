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
  /** Id of the control, such as to move the focus there. */
  id?: string;
  /** Read after the label and not shown, to tell alike rows apart, such as a name. */
  context?: string;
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
  id,
  onPress,
  isDisabled = false,
  href,
  isNewTab = false,
  context,
  ...name
}: ToolButtonProps) {
  const own = id !== undefined && { id };
  const content = (
    <>
      <Icon icon={icon} size={name.label === undefined ? 'md' : 'sm'} />
      {name.label}
      {/* The space is outside the hidden text: it would be trimmed inside. */}
      {context !== undefined && ' '}
      {context !== undefined && <span className="sr-only">{context}</span>}
    </>
  );
  if (href !== undefined) {
    return (
      <AriaLink
        {...own}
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
      {...own}
      {...(onPress && { onPress })}
      {...(name['aria-label'] !== undefined && { 'aria-label': name['aria-label'] })}
      isDisabled={isDisabled}
      className={tool({ withLabel: name.label !== undefined })}
    >
      {content}
    </AriaButton>
  );
}
