import { CircleAlert, Plus } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const step = tv({
  base: 'flex w-full min-w-0 flex-col gap-2 rounded-card border bg-surface text-ink',
  variants: {
    isSelected: { true: 'border-2 border-accent', false: 'border-line hover:border-edge' },
    isError: { true: 'border-2 border-danger', false: '' },
    isLive: { true: 'border-2 border-accent outline-6 outline-accent-soft', false: '' },
  },
  compoundVariants: [
    // Both rings stay visible on a selected step in error.
    { isError: true, isSelected: true, class: 'outline-2 outline-offset-2 outline-accent' },
  ],
});

/** Props of {@link BuilderStep}. */
export interface BuilderStepProps {
  /** A ServiceDrop. */
  mark: ReactNode;
  title: string;
  subtitle?: string;
  /** A StatusBadge. */
  status?: ReactNode;
  error?: string;
  isSelected?: boolean;
  isLive?: boolean;
  onPress?: () => void;
  /** ToolButtons under the step. */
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
  onPress,
  tools,
}: BuilderStepProps) {
  const errorId = useId();
  return (
    <div className={step({ isSelected, isError: error !== undefined, isLive })}>
      <Button
        {...(onPress && { onPress })}
        aria-pressed={isSelected}
        {...(error !== undefined && { 'aria-describedby': errorId })}
        className="flex min-h-8 w-full cursor-pointer items-center gap-3 rounded-card p-4 text-left pressed:scale-[0.985]"
      >
        {mark}
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="type-body-strong">{title}</span>
          {subtitle !== undefined && <span className="type-label text-ink-2">{subtitle}</span>}
        </span>
        {status}
      </Button>
      {error !== undefined && (
        <p id={errorId} className="flex items-start gap-2 px-4 pb-3 type-label text-danger">
          <Icon icon={CircleAlert} size="sm" />
          <span>{error}</span>
        </p>
      )}
      {tools !== undefined && (
        <div className="flex flex-wrap gap-1 border-t border-line px-2 py-1">{tools}</div>
      )}
    </div>
  );
}

/** The place of a step that is not chosen yet. */
export function EmptyStep({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <Button
      onPress={onPress}
      className="flex min-h-8 w-full cursor-pointer items-center justify-center gap-2 rounded-card border-2 border-dashed border-edge p-4 text-ink type-label hover:bg-s2 pressed:scale-[0.985]"
    >
      <Icon icon={Plus} />
      {label}
    </Button>
  );
}
