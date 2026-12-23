import type { LucideIcon } from 'lucide-react';
import {
  Button as AriaButton,
  type ButtonProps as AriaButtonProps,
  Link as AriaLink,
} from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';
import { Spinner } from './Spinner';

const button = tv({
  base: [
    'inline-flex cursor-pointer items-center justify-center gap-2 rounded-full text-center no-underline',
    'type-body-strong transition duration-press ease-standard pressed:scale-95',
    'disabled:cursor-not-allowed disabled:bg-s2 disabled:text-ink-2 disabled:shadow-none',
  ],
  variants: {
    variant: {
      primary: 'bg-accent text-on-accent hover:bg-accent-press',
      ink: 'bg-ink text-ground hover:opacity-85',
      line: 'bg-transparent text-ink shadow-[inset_0_0_0_2px_currentColor] hover:bg-s2',
      soft: 'bg-s2 text-ink hover:bg-line',
      danger: 'bg-danger-soft text-danger hover:bg-danger hover:text-on-danger',
    },
    size: {
      md: 'min-h-cta px-5 py-3',
      sm: 'min-h-target px-4 py-2',
    },
  },
});

/** Props of {@link Button}. */
export type ButtonProps = VariantProps<typeof button> & {
  label: string;
  icon?: LucideIcon;
  iconPosition?: 'start' | 'end';
} & (
    | ({
        href?: never;
        onPress?: AriaButtonProps['onPress'];
        type?: 'button' | 'submit' | 'reset';
        isDisabled?: boolean;
        /** Id of the text that explains the button. */
        'aria-describedby'?: string;
      } & Pending)
    | {
        /** Makes the button a link that looks like a button. */
        href: string;
        onPress?: never;
        type?: never;
        isDisabled?: boolean;
        isPending?: never;
        pendingLabel?: never;
        'aria-describedby'?: never;
      }
  );

type Pending =
  | { isPending?: false; pendingLabel?: string }
  | {
      /** Keeps the button focusable and ignores presses while an action runs. */
      isPending: boolean;
      /** Announced while pending. */
      pendingLabel: string;
    };

/** The main control for an action, or for a navigation that must stand out. */
export function Button(props: ButtonProps) {
  const { label, icon, iconPosition = 'start', variant = 'primary', size = 'md' } = props;
  const className = button({ variant, size });
  const glyph = icon && <Icon icon={icon} size="sm" />;
  const content = (
    <>
      {iconPosition === 'start' && glyph}
      {label}
      {iconPosition === 'end' && glyph}
    </>
  );

  if (props.href !== undefined) {
    return (
      <AriaLink href={props.href} isDisabled={props.isDisabled ?? false} className={className}>
        {content}
      </AriaLink>
    );
  }

  const { onPress, type = 'button', isDisabled = false, isPending = false } = props;
  return (
    <AriaButton
      {...(onPress && { onPress })}
      {...(props['aria-describedby'] !== undefined && {
        'aria-describedby': props['aria-describedby'],
      })}
      type={type}
      isDisabled={isDisabled}
      isPending={isPending}
      className={className}
    >
      {props.isPending && <Spinner size="sm" label={props.pendingLabel} />}
      {content}
    </AriaButton>
  );
}
