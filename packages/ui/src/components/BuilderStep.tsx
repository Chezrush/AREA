import { CircleAlert, type LucideIcon, Plus } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

// Above the necks of the connectors when it has a ring, else under them.
const step = tv({
  base: [
    'relative z-[1] flex w-full min-w-0 flex-col rounded-[34px] transition-transform duration-enter ease-ressort',
    // Forced colours drop the shadows that draw the card and its states.
    'forced-colors:outline-1 forced-colors:-outline-offset-1',
  ],
  variants: {
    isTrigger: { true: 'bg-mandarine text-cassis', false: 'bg-s1 text-ink' },
    isSelected: {
      true: 'z-[3] shadow-[inset_0_0_0_3px_var(--area-ink)] forced-colors:outline-3',
      false: '',
    },
    isError: {
      true: 'z-[3] shadow-[inset_0_0_0_3px_var(--area-danger)] forced-colors:outline-3',
      false: '',
    },
    isLive: {
      true: 'z-[3] shadow-[inset_0_0_0_3px_var(--area-success)] forced-colors:outline-3',
      false: '',
    },
    isNew: { true: 'motion-safe:animate-eclot', false: '' },
  },
  compoundVariants: [
    // The hover ring never replaces the ring of a state.
    {
      isSelected: false,
      isError: false,
      isLive: false,
      class: 'hover:shadow-[inset_0_0_0_2px_var(--area-edge)]',
    },
    {
      isTrigger: true,
      isSelected: true,
      class: 'shadow-[inset_0_0_0_3px_var(--area-cassis)]',
    },
    // Both rings stay visible on a selected step in error.
    {
      isError: true,
      isSelected: true,
      class:
        'shadow-[inset_0_0_0_3px_var(--area-danger),0_0_0_4px_var(--area-ground),0_0_0_7px_var(--area-ink)]',
    },
  ],
});

/** Props of {@link BuilderStep}. */
export interface BuilderStepProps {
  /** A ServiceDrop of size "lg". */
  mark: ReactNode;
  title: string;
  subtitle?: string;
  /** A StatusBadge. */
  status?: ReactNode;
  error?: string;
  isSelected?: boolean;
  isLive?: boolean;
  /** The step that starts the AREA: it takes the colour of the product. */
  isTrigger?: boolean;
  /** The step was just added: it pops in. */
  isNew?: boolean;
  onPress?: () => void;
  /** ToolButtons under the step. The last one, when there are several, goes to the end. */
  tools?: ReactNode;
}

/** A trigger, condition or reaction in the builder. */
export function BuilderStep({
  mark,
  title,
  subtitle,
  status,
  error,
  isSelected = false,
  isLive = false,
  isTrigger = false,
  isNew = false,
  onPress,
  tools,
}: BuilderStepProps) {
  const errorId = useId();
  return (
    <div
      className={step({
        isTrigger,
        isSelected,
        isError: error !== undefined,
        isLive,
        isNew,
      })}
    >
      <Button
        {...(onPress && { onPress })}
        aria-pressed={isSelected}
        {...(error !== undefined && { 'aria-describedby': errorId })}
        className={`flex min-h-[104px] w-full cursor-pointer items-center gap-[18px] rounded-[34px] py-[14px] pr-[18px] pl-[22px] text-left transition-transform duration-press motion-safe:pressed:scale-[0.985] ${isTrigger ? 'focus-visible:outline-cassis' : ''}`}
      >
        {mark}
        <span className="flex min-w-0 flex-1 flex-col gap-[2px]">
          <span className="text-[1.125rem] leading-snug font-bold tracking-[-0.014em]">
            {title}
          </span>
          {subtitle !== undefined && (
            <span className={`type-label text-[0.875rem] ${isTrigger ? '' : 'text-ink-2'}`}>
              {subtitle}
            </span>
          )}
        </span>
        {status !== undefined && (
          // In the builder a state is written on the step itself, without the pill behind it.
          <span className={`*:bg-transparent *:px-0 ${isTrigger ? '*:text-cassis' : ''}`}>
            {status}
          </span>
        )}
      </Button>
      {error !== undefined && (
        <p
          id={errorId}
          className={`-mt-1 flex items-start gap-2 pr-[18px] pb-[14px] pl-[100px] type-label ${isTrigger ? '' : 'text-danger'}`}
        >
          <Icon icon={CircleAlert} size="sm" />
          <span>{error}</span>
        </p>
      )}
      {tools !== undefined && (
        <div
          className={`mx-2 flex flex-wrap gap-1 border-t px-1 pt-1 pb-2 [&>*:last-child:not(:first-child)]:ml-auto ${isTrigger ? 'border-cassis/20 *:text-cassis' : 'border-line'}`}
        >
          {tools}
        </div>
      )}
    </div>
  );
}

/** Props of {@link EmptyStep}. */
export interface EmptyStepProps {
  label: string;
  /** Such as why this step is optional. */
  description?: string;
  /** A plus by default. */
  icon?: LucideIcon;
  /** Instead of the icon, such as a pale ServiceDrop holding a plus. */
  mark?: ReactNode;
  /** Without it the place only says that nothing happens there. */
  onPress?: () => void;
}

/** The place of a step that is not chosen yet. */
export function EmptyStep({ label, description, icon = Plus, mark, onPress }: EmptyStepProps) {
  const content = (
    <>
      {mark ?? (
        <span className="text-ink-2">
          <Icon icon={icon} />
        </span>
      )}
      <span className="flex min-w-0 flex-col gap-[2px]">
        <span className="text-[1.125rem] leading-snug font-bold tracking-[-0.014em]">{label}</span>
        {description !== undefined && <span className="type-label text-ink-2">{description}</span>}
      </span>
    </>
  );
  const place =
    'relative z-[1] flex min-h-[104px] w-full items-center gap-[18px] rounded-[34px] border-2 border-dashed border-edge bg-ground px-[22px] py-[14px] text-left text-ink';
  return onPress ? (
    <Button
      onPress={onPress}
      className={`${place} cursor-pointer transition-transform duration-press hover:bg-s2 motion-safe:pressed:scale-[0.985]`}
    >
      {content}
    </Button>
  ) : (
    <div className={place}>{content}</div>
  );
}
