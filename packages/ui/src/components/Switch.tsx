import { Switch as AriaSwitch, type SwitchProps as AriaSwitchProps } from 'react-aria-components';

/** Props of {@link Switch}. */
export type SwitchProps = Pick<
  AriaSwitchProps,
  'isSelected' | 'defaultSelected' | 'onChange' | 'isDisabled'
> & {
  /** Says what is switched, such as "Enable Daily digest". */
  label: string;
  /** Writes the label next to the control. Without it the label is only read. */
  showLabel?: boolean;
};

/** An immediate on or off. Ink when on: the accent is kept for activity. */
export function Switch({ label, showLabel = false, ...props }: SwitchProps) {
  return (
    <AriaSwitch
      {...props}
      className="group inline-flex min-h-target cursor-pointer items-center gap-3 text-ink type-body disabled:cursor-not-allowed disabled:opacity-45"
    >
      <span className="flex h-6 w-[3.25rem] shrink-0 items-center rounded-full bg-edge px-[3px] transition-colors duration-state group-selected:bg-ink group-focus-visible:outline-3 group-focus-visible:outline-offset-3 group-focus-visible:outline-accent">
        <span className="size-[26px] rounded-full bg-surface transition-transform duration-state ease-spring group-selected:translate-x-[20px]" />
      </span>
      <span className={showLabel ? '' : 'sr-only'}>{label}</span>
    </AriaSwitch>
  );
}
