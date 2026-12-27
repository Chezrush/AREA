import type { LucideIcon } from 'lucide-react';
import {
  Button as AriaButton,
  type ButtonProps as AriaButtonProps,
  Link as AriaLink,
} from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';
import { press } from './press';
import { Spinner } from './Spinner';

const button = tv({
  base: [
    'inline-flex cursor-pointer items-center justify-center gap-[10px] rounded-full text-center no-underline',
    'font-web font-bold leading-[1.2] tracking-[-0.02em]',
    press,
    'motion-safe:hover:-translate-y-[2px] motion-safe:pressed:translate-y-0',
    // Faded in its own colours: the reason is written beside it, see DisabledWithReason.
    'disabled:translate-y-0 disabled:cursor-not-allowed disabled:opacity-50',
  ],
  variants: {
    variant: {
      primary: 'bg-accent text-on-accent hover:bg-accent-press disabled:hover:bg-accent',
      ink: 'bg-ink text-ground',
      // Takes the colour of the text around it, so that it also reads on a syrup.
      line: 'bg-transparent text-[color:inherit] shadow-[inset_0_0_0_2px_currentColor] hover:bg-[color-mix(in_oklab,currentColor_10%,transparent)] disabled:hover:bg-transparent',
      // Off, it keeps its ground and only its words are quieter.
      soft: 'bg-s2 text-ink hover:bg-line disabled:text-ink-2 disabled:opacity-100 disabled:hover:bg-s2',
      danger: 'bg-grenadine text-cassis',
      // A secondary action beside another button: words and an icon, without a ground.
      quiet:
        'bg-transparent font-medium text-[color:inherit] hover:bg-[color-mix(in_oklab,currentColor_10%,transparent)] disabled:hover:bg-transparent',
      // The dark pill of a syrup surface: the same in both themes.
      cassis: 'bg-cassis text-orgeat',
    },
    size: {
      md: 'min-h-cta px-5 py-3 text-[1.125rem]',
      sm: 'min-h-[46px] px-[20px] py-2 text-[1rem]',
    },
    isFullWidth: { true: 'w-full', false: '' },
  },
});

/** Props of {@link Button}. */
export type ButtonProps = VariantProps<typeof button> & {
  label: string;
  icon?: LucideIcon;
  iconPosition?: 'start' | 'end';
  /** Takes the whole width, as the submit button of a form. */
  isFullWidth?: boolean;
  /** Read instead of the label, to tell alike buttons apart. It must contain the label. */
  'aria-label'?: string;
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
  const className = button({ variant, size, isFullWidth: props.isFullWidth ?? false });
  const name = props['aria-label'] !== undefined && { 'aria-label': props['aria-label'] };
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
      <AriaLink
        {...name}
        href={props.href}
        isDisabled={props.isDisabled ?? false}
        className={className}
      >
        {content}
      </AriaLink>
    );
  }

  const { onPress, type = 'button', isDisabled = false, isPending = false } = props;
  return (
    <AriaButton
      {...name}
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
