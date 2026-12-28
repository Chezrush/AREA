import { Check } from 'lucide-react';
import { Switch as AriaSwitch, type SwitchProps as AriaSwitchProps } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Switch}. */
export type SwitchProps = Pick<
  AriaSwitchProps,
  'isSelected' | 'defaultSelected' | 'onChange' | 'isDisabled' | 'isReadOnly'
> & {
  /** Says what is switched, such as "Enable Daily digest". */
  label: string;
  /** Writes the label next to the control. Without it the label is only read. */
  showLabel?: boolean;
  /**
   * Shows the label before the switch. On a line of its own, as in a form, the switch goes to the
   * far end.
   */
  isLabelFirst?: boolean;
};

/**
 * An immediate on or off. The knob stretches like a drop: the leading edge leaves fast, the other
 * follows on a spring. On, it turns pistache and shows a tick.
 */
export function Switch({ label, showLabel = false, isLabelFirst = false, ...props }: SwitchProps) {
  return (
    <AriaSwitch
      {...props}
      className={`group min-h-target cursor-pointer items-center gap-3 type-body disabled:cursor-not-allowed disabled:opacity-45 data-readonly:cursor-progress ${
        isLabelFirst ? 'flex flex-row-reverse justify-between type-body-strong' : 'inline-flex'
      }`}
    >
      <span className="relative h-[44px] w-[68px] shrink-0 rounded-full outline-(--tone-ink,var(--area-ink)) before:absolute before:inset-x-0 before:inset-y-[3px] before:rounded-full before:border before:border-transparent before:bg-edge before:transition-colors before:duration-state group-selected:before:bg-(--switch-on,var(--area-cassis)) group-focus-visible:outline-3 group-focus-visible:outline-offset-3">
        <span className="absolute top-[7px] right-[34px] left-[4px] flex h-[30px] items-center justify-center rounded-full border border-transparent bg-orgeat text-transparent group-pressed:right-[26px] group-selected:right-[4px] group-selected:left-[34px] group-selected:bg-pistache group-selected:text-cassis group-selected:group-pressed:left-[26px] motion-safe:[transition:left_260ms_cubic-bezier(.3,0,.1,1),right_640ms_var(--area-ressort-doux)] motion-safe:group-selected:[transition:right_200ms_cubic-bezier(.3,0,.1,1),left_720ms_var(--area-ressort-doux),background-color_300ms]">
          <span className="invisible flex group-selected:visible">
            <Icon icon={Check} size="sm" />
          </span>
        </span>
      </span>
      <span className={showLabel || isLabelFirst ? '' : 'sr-only'}>{label}</span>
    </AriaSwitch>
  );
}
